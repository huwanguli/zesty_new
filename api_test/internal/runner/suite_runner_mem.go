package runner

import (
	"Zest/internal/model"
	"Zest/internal/zerr"
	"fmt"
	"sync"
)

// RunSuiteCases runs cases in-memory with DAG dependency scheduling.
// onCaseDone is called synchronously in the main loop after each case completes.
func RunSuiteCases(cases []*model.TestCase, failFast bool, onCaseDone func(CaseExecution)) SuiteResult {
	result := SuiteResult{}

	if onCaseDone == nil {
		onCaseDone = func(CaseExecution) {}
	}

	casesByID := map[string]loadedCaseMem{}
	dependents := map[string][]string{}
	indegree := map[string]int{}
	finalized := map[string]bool{}

	addDetail := func(caseKey, caseName string, cr CaseResult) {
		if finalized[caseKey] {
			return
		}
		finalized[caseKey] = true
		ce := CaseExecution{
			CasePath: caseKey,
			CaseID:   caseKey,
			CaseName: caseName,
			Result:   cr,
		}
		result.Details = append(result.Details, ce)
		onCaseDone(ce)
		switch cr.Status {
		case CasePassed:
			result.Passed++
		case CaseSkipped:
			result.Skipped++
		case CaseFailed:
			result.Failed++
		}
	}

	// 1) build index
	for _, tc := range cases {
		id := tc.ID
		if id == "" {
			id = tc.Name
		}
		if id == "" {
			continue
		}
		if _, exists := casesByID[id]; exists {
			addDetail(id, tc.Name, CaseResult{
				Status:    CaseFailed,
				Passed:    false,
				ErrorCode: string(zerr.DependencyError),
				Error:     "duplicate case id: " + id,
			})
			continue
		}
		// deep copy so concurrent runs don't mutate original
		tcCopy := cloneCase(tc)
		casesByID[id] = loadedCaseMem{tc: tcCopy}
	}

	// 2) validate deps + build graph
	for id, lc := range casesByID {
		if finalized[id] {
			continue
		}
		validNeeds := 0
		for _, need := range lc.tc.Needs {
			if _, ok := casesByID[need]; !ok {
				addDetail(id, lc.tc.Name, CaseResult{
					Status:    CaseFailed,
					Passed:    false,
					ErrorCode: string(zerr.DependencyError),
					Error:     fmt.Sprintf("unknown dependency: %s", need),
				})
				validNeeds = -1
				break
			}
			validNeeds++
			dependents[need] = append(dependents[need], id)
		}
		if validNeeds >= 0 {
			indegree[id] = validNeeds
		}
	}

	// cycle check
	graph := map[string][]string{}
	for id, lc := range casesByID {
		if finalized[id] {
			continue
		}
		graph[id] = append([]string{}, lc.tc.Needs...)
	}
	if cyc := findCycle(graph); len(cyc) > 0 {
		cycleMsg := "dependency cycle detected: " + joinCycle(cyc)
		inCycle := map[string]bool{}
		for _, id := range cyc {
			inCycle[id] = true
		}
		for id := range inCycle {
			if lc, ok := casesByID[id]; ok {
				addDetail(id, lc.tc.Name, CaseResult{
					Status:    CaseFailed,
					Passed:    false,
					ErrorCode: string(zerr.DependencyError),
					Error:     cycleMsg,
				})
			}
		}
	}

	// 3) schedule
	type doneMsg struct {
		id string
		cr CaseResult
	}
	var mu sync.Mutex
	sharedVars := map[string]interface{}{}
	statusMap := map[string]CaseResult{}

	runCh := make(chan string, len(casesByID))
	doneCh := make(chan doneMsg, len(casesByID))

	workerCount := getSuiteWorkers()
	var wg sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range runCh {
				lc := casesByID[id]

				mu.Lock()
				localShared := map[string]interface{}{}
				for k, v := range sharedVars {
					localShared[k] = v
				}
				mu.Unlock()

				runCase := cloneCase(lc.tc)
				runCase.Variables = mergeVars(runCase.Variables, localShared)

				cr := RunCase(runCase)
				doneCh <- doneMsg{id: id, cr: cr}
			}
		}()
	}

	pending := 0
	failFastTriggered := false

	for id := range casesByID {
		if finalized[id] {
			continue
		}
		if indegree[id] == 0 {
			runCh <- id
			pending++
		}
	}

	target := len(casesByID) - len(finalized)
	processed := 0

	for processed < target && pending > 0 {
		msg := <-doneCh
		pending--
		processed++

		lc := casesByID[msg.id]
		statusMap[msg.id] = msg.cr
		addDetail(msg.id, lc.tc.Name, msg.cr)

		if msg.cr.Status == CasePassed {
			mu.Lock()
			for k, v := range msg.cr.Extracts {
				sharedVars[k] = v
			}
			mu.Unlock()
		} else if failFast {
			failFastTriggered = true
		}

		if failFastTriggered {
			continue
		}

		if msg.cr.Status == CasePassed {
			for _, depID := range dependents[msg.id] {
				if finalized[depID] {
					continue
				}
				indegree[depID]--
				if indegree[depID] == 0 {
					allSuccess := true
					for _, need := range casesByID[depID].tc.Needs {
						if r, ok := statusMap[need]; !ok || r.Status != CasePassed {
							allSuccess = false
							break
						}
					}
					if allSuccess {
						runCh <- depID
						pending++
					}
				}
			}
		}
	}

	close(runCh)
	wg.Wait()

	// 4) finalize remain
	for id, lc := range casesByID {
		if finalized[id] {
			continue
		}
		reason := "skipped: dependency failed or cycle detected"
		if failFast && failFastTriggered {
			reason = "skipped by fail-fast"
		}
		addDetail(id, lc.tc.Name, CaseResult{
			Status:    CaseSkipped,
			Passed:    false,
			ErrorCode: string(zerr.DependencyError),
			Error:     reason,
		})
	}

	result.Total = len(result.Details)
	return result
}

type loadedCaseMem struct {
	tc *model.TestCase
}
