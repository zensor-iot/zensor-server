package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"zensor-server/internal/infra/httpserver"
	"zensor-server/internal/maintenance/httpapi/internal"
	"zensor-server/internal/maintenance/usecases"

	maintenanceDomain "zensor-server/internal/maintenance/domain"

	shareddomain "zensor-server/internal/shared_kernel/domain"
)

const (
	createExecutionErrMessage           = "failed to create maintenance execution"
	getExecutionErrMessage              = "failed to get maintenance execution"
	markCompletedErrMessage             = "failed to mark execution as completed"
	executionNotFoundErrMessage         = "maintenance execution not found"
	executionAlreadyCompletedErrMessage = "maintenance execution is already completed"
	executionNotNextPendingErrMessage   = "only the next pending maintenance execution can be completed before its scheduled date"
)

func NewExecutionController(
	service usecases.ExecutionService,
	activityService usecases.ActivityService,
) *ExecutionController {
	return &ExecutionController{
		service:         service,
		activityService: activityService,
	}
}

var _ httpserver.Controller = &ExecutionController{}

type ExecutionController struct {
	service         usecases.ExecutionService
	activityService usecases.ActivityService
}

func (c *ExecutionController) AddRoutes(router *http.ServeMux) {
	router.Handle("POST /v1/maintenance/executions", c.createExecution())
	router.Handle("GET /v1/maintenance/executions", c.listExecutions())
	router.Handle("GET /v1/maintenance/executions/{id}", c.getExecution())
	router.Handle("POST /v1/maintenance/executions/{id}/complete", c.markCompleted())
}

func (c *ExecutionController) createExecution() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body internal.ExecutionCreateRequest
		err := httpserver.DecodeJSONBody(r, &body)
		if err != nil {
			http.Error(w, createExecutionErrMessage, http.StatusBadRequest)
			return
		}

		execution, err := maintenanceDomain.NewExecutionBuilder().
			WithActivityID(shareddomain.ID(body.ActivityID)).
			WithScheduledDate(body.ScheduledDate).
			WithFieldValues(body.FieldValues).
			Build()
		if err != nil {
			slog.Error("building maintenance execution", slog.String("error", err.Error()))
			http.Error(w, createExecutionErrMessage, http.StatusBadRequest)
			return
		}

		err = c.service.CreateExecution(r.Context(), execution)
		if err != nil {
			slog.Error("creating maintenance execution", slog.String("error", err.Error()))
			http.Error(w, createExecutionErrMessage, http.StatusInternalServerError)
			return
		}

		response := internal.ToExecutionResponse(execution)
		httpserver.ReplyJSONResponse(w, http.StatusCreated, response)
	}
}

func (c *ExecutionController) listExecutions() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		listPaginated(w, r, "activity_id", "activity_id is required", c.service.ListExecutionsByActivity, internal.ToExecutionResponse, "maintenance executions")
	}
}

func (c *ExecutionController) getExecution() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		execution, err := c.service.GetExecution(r.Context(), shareddomain.ID(id))
		if err != nil {
			if errors.Is(err, usecases.ErrExecutionNotFound) {
				http.Error(w, executionNotFoundErrMessage, http.StatusNotFound)
				return
			}
			slog.Error("getting maintenance execution", slog.String("error", err.Error()))
			http.Error(w, getExecutionErrMessage, http.StatusInternalServerError)
			return
		}

		response := internal.ToExecutionResponse(execution)
		httpserver.ReplyJSONResponse(w, http.StatusOK, response)
	}
}

func (c *ExecutionController) markCompleted() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var body internal.ExecutionCompleteRequest
		err := httpserver.DecodeJSONBody(r, &body)
		if err != nil {
			http.Error(w, markCompletedErrMessage, http.StatusBadRequest)
			return
		}

		err = c.service.MarkExecutionCompleted(r.Context(), shareddomain.ID(id), body.CompletedBy, body.FieldValues)
		if err != nil {
			if errors.Is(err, usecases.ErrExecutionNotFound) {
				http.Error(w, executionNotFoundErrMessage, http.StatusNotFound)
				return
			}
			if errors.Is(err, usecases.ErrExecutionNotNextPending) {
				http.Error(w, executionNotNextPendingErrMessage, http.StatusConflict)
				return
			}
			slog.Error("marking execution as completed", slog.String("error", err.Error()))
			http.Error(w, markCompletedErrMessage, http.StatusInternalServerError)
			return
		}

		httpserver.ReplyJSONResponse(w, http.StatusOK, nil)
	}
}
