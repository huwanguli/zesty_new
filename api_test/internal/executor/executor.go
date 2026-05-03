package executor

import "Zest/internal/model"

type Executor interface {
	Name() string
	Execute(req model.GenericRequest) (*model.GenericResponse, error)
}
