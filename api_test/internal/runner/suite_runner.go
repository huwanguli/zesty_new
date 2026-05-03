package runner

import (
	"Zest/internal/loader"
	"Zest/internal/model"
	"Zest/internal/zerr"
	"fmt"
	"path/filepath"
	"sync"
)

type SuiteResult struct {
	Total   int
	Passed  int
	Failed  int
	Skipped int
	Details []CaseExecution
}

type CaseExecution struct {
	CasePath string
	CaseID   string
	CaseName string
	Result   CaseResult
}

type loadedCase struct {
	path string
	tc   *model.TestCase
}

func mergeVars(base, overlay map[string]interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overlay {
		out[k] = v
	}
	return out
}

func RunSuite(suitePath string, ts *model.TestSuite) SuiteResult {
	baseDir := filepath.Dir(suitePath)
	result := SuiteResult{}

	casesByID := map[string]loadedCase{}
	dependents := map[string][]string{} // A -> who depends on A
	indegree := map[string]int{}

	finalized := map[string]bool{}
	addDetail := func(casePath, caseID, caseName string, cr CaseResult) {
		if finalized[caseID] {
			return
		}
		finalized[caseID] = true
		result.Details = append(result.Details, CaseExecution{
			CasePath: casePath, CaseID: caseID, CaseName: caseName, Result: cr,
		})
		switch cr.Status {
		case CasePassed:
			result.Passed++
		case CaseSkipped:
			result.Skipped++
		case CaseFailed:
			result.Failed++
		}
	}

	// 1) load
	for _, p := range ts.Cases {
		full := p
		if !filepath.IsAbs(p) {
			full = filepath.Join(baseDir, p)
		}
		tc, err := loader.LoadCase(full)
		if err != nil {
			id := full
			addDetail(full, id, full, CaseResult{
				Status:    CaseFailed,
				Passed:    false,
				ErrorCode: string(zerr.ConfigError),
				Error:     "load case failed: " + err.Error(),
			})
			continue
		}
		if tc.ID == "" {
			tc.ID = tc.Name
		}
		if tc.ID == "" {
			tc.ID = full
		}
		if _, exists := casesByID[tc.ID]; exists {
			addDetail(full, tc.ID, tc.Name, CaseResult{
				Status:    CaseFailed,
				Passed:    false,
				ErrorCode: string(zerr.DependencyError),
				Error:     "duplicate case id: " + tc.ID,
			})
			continue
		}
		casesByID[tc.ID] = loadedCase{path: full, tc: tc}
	}

	// 2) validate deps + build graph（只统计有效依赖）
	for id, lc := range casesByID {
		if finalized[id] {
			continue
		}
		validNeeds := 0
		for _, need := range lc.tc.Needs {
			if _, ok := casesByID[need]; !ok {
				addDetail(lc.path, id, lc.tc.Name, CaseResult{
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
				addDetail(lc.path, id, lc.tc.Name, CaseResult{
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

	// 关键：只按“未 finalized 的可执行数”来收敛
	target := len(casesByID) - len(finalized)
	processed := 0

	for processed < target && pending > 0 {
		msg := <-doneCh
		pending--
		processed++

		lc := casesByID[msg.id]
		statusMap[msg.id] = msg.cr
		addDetail(lc.path, msg.id, lc.tc.Name, msg.cr)

		if msg.cr.Status == CasePassed {
			mu.Lock()
			for k, v := range msg.cr.Extracts {
				sharedVars[k] = v
			}
			mu.Unlock()
		} else if ts.FailFast {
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
		if ts.FailFast && failFastTriggered {
			reason = "skipped by fail-fast"
		}
		addDetail(lc.path, id, lc.tc.Name, CaseResult{
			Status:    CaseSkipped,
			Passed:    false,
			ErrorCode: string(zerr.DependencyError),
			Error:     reason,
		})
	}

	result.Total = len(result.Details)
	return result
}
