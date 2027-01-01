package handlers

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/cvhariharan/flowctl/internal/core"
	"github.com/cvhariharan/flowctl/internal/core/models"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

const (
	optionsRequestIDHeader = "X-Options-Request-ID"
	importBodyOverhead     = 4 << 10
)

// populateRemoteOptions calls core.PopulateRemoteOptions and handles errors.
// strict=false logs errors and falls back to static options; strict=true returns an HTTP error.
func (h *Handler) populateRemoteOptions(c echo.Context, flow *models.Flow, namespace string, inputVals map[string]interface{}, strict bool) error {
	errs := h.co.PopulateRemoteOptions(c.Request().Context(), flow, namespace, inputVals)
	for inputName, err := range errs {
		if strict {
			return wrapError(ErrOperationFailed, fmt.Sprintf("could not fetch remote options for input %s", inputName), err, nil)
		}
		h.logger.Warn("failed to fetch remote options, using static fallback", "input", inputName, "error", err)
	}
	return nil
}

// convertRequestInputs converts request values from strings to their appropriate types based on flow input definitions
func convertRequestInputs(req map[string]interface{}, flow models.Flow) error {
	for _, input := range flow.Inputs {
		value, exists := req[input.Name]
		if !exists {
			continue
		}

		if strVal, ok := value.(string); ok {
			switch input.Type {
			case models.INPUT_TYPE_NUMBER:
				if strVal == "" {
					// Let validation handle empty required fields
					continue
				}
				// Try to parse as int first, then float
				if intVal, err := strconv.Atoi(strVal); err == nil {
					req[input.Name] = intVal
				} else if floatVal, err := strconv.ParseFloat(strVal, 64); err == nil {
					req[input.Name] = floatVal
				} else {
					return fmt.Errorf("field %s must be a valid number", input.Name)
				}
			case models.INPUT_TYPE_CHECKBOX:
				// Convert string to boolean
				req[input.Name] = strVal == "true"
			case models.INPUT_TYPE_STRING, models.INPUT_TYPE_PASSWORD, models.INPUT_TYPE_FILE, models.INPUT_TYPE_DATETIME, models.INPUT_TYPE_SELECT:
				// Keep as string
				continue
			}
		}
	}
	return nil
}

// processFileUpload handles a single file upload and saves it to the artifacts directory
func (h *Handler) processFileUpload(c echo.Context, input models.Input, execID string, globalMaxSize int64) (string, error) {
	file, err := c.FormFile(input.Name)
	if err != nil {
		if input.Required {
			return "", fmt.Errorf("file %s is required", input.Name)
		}
		return "", nil
	}

	maxSize := globalMaxSize
	if input.MaxFileSize > 0 {
		maxSize = input.MaxFileSize
	}

	if file.Size > maxSize {
		return "", fmt.Errorf("file %s exceeds maximum size of %dMB", input.Name, maxSize/(1024*1024))
	}

	artifactDir := filepath.Join(os.TempDir(), fmt.Sprintf("artifacts-store-%s", execID), "uploads")
	if err := os.MkdirAll(artifactDir, 0700); err != nil {
		return "", fmt.Errorf("could not create artifacts directory: %w", err)
	}

	filename := filepath.Base(filepath.Clean(file.Filename))
	if filename == "" || filename == "." || filename == ".." {
		filename = fmt.Sprintf("uploaded_%s", input.Name)
	}

	filename = fmt.Sprintf("%s_%s", input.Name, filename)
	filePath := filepath.Join(artifactDir, filename)

	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("failed to save uploaded file: %w", err)
	}

	return filePath, nil
}

// processFlowInputs processes all flow inputs from the request and returns a map of input values
func (h *Handler) processFlowInputs(c echo.Context, flow models.Flow, execID string, globalMaxSize int64) (map[string]interface{}, error) {
	req := make(map[string]interface{})

	for _, input := range flow.Inputs {
		switch input.Type {
		case models.INPUT_TYPE_FILE:
			filePath, err := h.processFileUpload(c, input, execID, globalMaxSize)
			if err != nil {
				return nil, err
			}
			if filePath != "" {
				req[input.Name] = filePath
			}
		case models.INPUT_TYPE_CHECKBOX:
			if c.FormValue(input.Name) != "" {
				req[input.Name] = "true"
			} else {
				req[input.Name] = "false"
			}
		case models.INPUT_TYPE_NODE:
			form, err := c.FormParams()
			if err != nil {
				return nil, err
			}
			if values := form[input.Name]; len(values) > 0 {
				req[input.Name] = values
			}
		default:
			if value := c.FormValue(input.Name); value != "" {
				req[input.Name] = value
			}
		}
	}

	return req, nil
}

func (h *Handler) HandleFlowTrigger(c echo.Context) error {
	user, err := h.getUserInfo(c)
	if err != nil {
		return wrapError(ErrAuthenticationFailed, "could not get user details", err, nil)
	}

	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	// Parse scheduled_at query param if provided
	var scheduledAt *time.Time
	if scheduledAtStr := c.QueryParam("scheduled_at"); scheduledAtStr != "" {
		t, err := time.Parse(time.RFC3339, scheduledAtStr)
		if err != nil {
			return wrapError(ErrValidationFailed, "invalid scheduled_at format, expected RFC3339", err, nil)
		}
		if t.Before(time.Now()) {
			return wrapError(ErrValidationFailed, "scheduled_at must be in the future", nil, nil)
		}
		scheduledAt = &t
	}

	f, err := h.co.GetFlowByID(c.Param("flow"), namespace)
	if err != nil {
		return wrapError(ErrResourceNotFound, "could not get flow", err, nil)
	}

	if len(f.Actions) == 0 {
		return wrapError(ErrValidationFailed, "no actions in flow", nil, nil)
	}

	execID := uuid.NewString()
	globalMaxSize := h.config.App.MaxFileUploadSize

	req, err := h.processFlowInputs(c, f, execID, globalMaxSize)
	if err != nil {
		return wrapError(ErrValidationFailed, err.Error(), err, nil)
	}

	if err := convertRequestInputs(req, f); err != nil {
		return wrapError(ErrInvalidInput, "input conversion error", err, nil)
	}

	optionsRequestID := c.Request().Header.Get(optionsRequestIDHeader)
	if err := h.co.PrepareAndValidateInputs(c.Request().Context(), &f, namespace, req, optionsRequestID); err != nil {
		return wrapError(ErrValidationFailed, "", err, FlowInputValidationError{
			FieldName:  err.FieldName,
			ErrMessage: err.Msg,
		})
	}

	// Add to queue
	execID, err = h.co.QueueFlowExecutionWithExecID(c.Request().Context(), f, req, user.ID, namespace, execID, scheduledAt)
	if err != nil {
		return wrapError(ErrOperationFailed, fmt.Sprintf("could not trigger flow: %v", err), err, nil)
	}

	resp := FlowTriggerResp{
		ExecID: execID,
	}
	if scheduledAt != nil {
		scheduledAtStr := scheduledAt.Format(TimeFormat)
		resp.ScheduledAt = &scheduledAtStr
	}
	return c.JSON(http.StatusOK, resp)
}

func (h *Handler) HandleLogDownload(c echo.Context) error {
	if _, err := h.authorizeExecutionAccess(c); err != nil {
		return err
	}
	namespace := c.Get("namespace").(string)
	logID := c.Param("logID")

	c.Response().Header().Set("Content-Type", "application/octet-stream")
	c.Response().Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.log"`, logID))
	c.Response().WriteHeader(http.StatusOK)

	if err := h.co.DownloadLogs(c.Request().Context(), logID, namespace, c.Response()); err != nil {
		h.logger.Error("log download error", "logID", logID, "error", err)
		return err
	}

	return nil
}

func (h *Handler) HandleFlowsPagination(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	user, err := h.getUserInfo(c)
	if err != nil {
		return wrapError(ErrAuthenticationFailed, "could not get user details", err, nil)
	}

	var req PaginateRequest
	if err := c.Bind(&req); err != nil {
		return wrapError(ErrInvalidInput, "invalid request", err, nil)
	}

	if req.Page < 0 || req.Count < 0 {
		return wrapError(ErrInvalidPagination, "invalid request, page or count per page cannot be less than 0", fmt.Errorf("page and count per page less than zero"), nil)
	}

	if req.Page > 0 {
		req.Page -= 1
	}

	if req.Count == 0 {
		req.Count = CountPerPage
	}

	flows, pageCount, totalCount, err := h.co.SearchFlows(c.Request().Context(), namespace, user.ID, req.Filter, req.Count, req.Count*req.Page)
	if err != nil {
		return wrapError(ErrOperationFailed, "could not search flows", err, nil)
	}

	flowItems := make([]FlowListItem, len(flows))
	for i, flow := range flows {
		flowItems[i] = coreFlowToFlow(flow)
	}

	nextRuns, err := h.co.GetNextScheduledRuns(c.Request().Context(), namespace, flowSlugs(flowItems))
	if err != nil {
		return wrapError(ErrOperationFailed, "could not get next scheduled runs", err, nil)
	}
	attachNextRuns(flowItems, nextRuns)

	lastRuns, err := h.co.GetLastRuns(c.Request().Context(), namespace, user.ID, flowSlugs(flowItems))
	if err != nil {
		return wrapError(ErrOperationFailed, "could not get last runs", err, nil)
	}
	attachLastRuns(flowItems, lastRuns)

	return c.JSON(http.StatusOK, FlowsPaginateResponse{
		Flows:      flowItems,
		PageCount:  pageCount,
		TotalCount: totalCount,
	})
}

func (h *Handler) HandleGetFlow(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	req := FlowGetReq{FlowID: c.Param("flowID")}
	if err := h.validate.Struct(req); err != nil {
		return wrapError(ErrValidationFailed, fmt.Sprintf("request validation failed: %s", formatValidationErrors(err)), err, nil)
	}

	flow, err := h.co.GetFlowByID(req.FlowID, namespace)
	if err != nil {
		return wrapError(ErrResourceNotFound, "flow not found", err, nil)
	}

	return c.JSON(http.StatusOK, flow)
}

func (h *Handler) HandleGetExecutionSummary(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	req := ExecutionGetReq{ExecID: c.Param("execID")}
	if err := h.validate.Struct(req); err != nil {
		return wrapError(ErrValidationFailed, fmt.Sprintf("request validation failed: %s", formatValidationErrors(err)), err, nil)
	}

	execSummary, err := h.co.GetExecutionSummaryByExecID(c.Request().Context(), req.ExecID, namespace)
	if err != nil {
		return wrapError(ErrResourceNotFound, "execution not found", err, nil)
	}

	userInfo, err := h.getUserInfo(c)
	if err != nil {
		return wrapError(ErrForbidden, "could not get user info", err, nil)
	}

	if err := h.authorizeExecutionView(c.Request().Context(), userInfo.ID, namespace, execSummary); err != nil {
		return err
	}

	response := coreExecutionSummaryToExecutionSummary(execSummary)
	return c.JSON(http.StatusOK, response)
}

func (h *Handler) HandleExecutionsPagination(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	flowID := c.Param("flowID")
	if flowID == "" {
		return wrapError(ErrRequiredFieldMissing, "flow ID cannot be empty", nil, nil)
	}

	var req PaginateRequest
	if err := c.Bind(&req); err != nil {
		return wrapError(ErrInvalidInput, "invalid request", err, nil)
	}

	if req.Page < 0 || req.Count < 0 {
		return wrapError(ErrInvalidPagination, "invalid request, page or count per page cannot be less than 0", fmt.Errorf("page and count per page less than zero"), nil)
	}

	if req.Page > 0 {
		req.Page -= 1
	}

	if req.Count == 0 {
		req.Count = CountPerPage
	}

	userInfo, err := h.getUserInfo(c)
	if err != nil {
		return wrapError(ErrForbidden, "could not get user info", err, nil)
	}

	flow, err := h.co.GetFlowByID(flowID, namespace)
	if err != nil {
		return wrapError(ErrResourceNotFound, "flow not found", err, nil)
	}

	executions, pageCount, totalCount, err := h.co.GetExecutionSummaryPaginated(c.Request().Context(), flow, namespace, userInfo.ID, req.Count, req.Count*req.Page)
	if err != nil {
		return wrapError(ErrOperationFailed, "could not get paginated executions", err, nil)
	}

	executionItems := make([]ExecutionSummary, len(executions))
	for i, exec := range executions {
		executionItems[i] = coreExecutionSummaryToExecutionSummary(exec)
	}

	return c.JSON(http.StatusOK, ExecutionsPaginateResponse{
		Executions: executionItems,
		PageCount:  pageCount,
		TotalCount: totalCount,
	})
}

func (h *Handler) HandleAllExecutionsPagination(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	var req ExecutionsPaginateRequest
	if err := c.Bind(&req); err != nil {
		return wrapError(ErrInvalidInput, "invalid request", err, nil)
	}
	if err := h.validate.Struct(req); err != nil {
		return wrapError(ErrValidationFailed, fmt.Sprintf("request validation failed: %s", formatValidationErrors(err)), err, nil)
	}

	if req.Page < 0 || req.Count < 0 {
		return wrapError(ErrInvalidPagination, "invalid request, page or count per page cannot be less than 0", fmt.Errorf("page and count per page less than zero"), nil)
	}

	if req.Page > 0 {
		req.Page -= 1
	}

	if req.Count == 0 {
		req.Count = CountPerPage
	}

	filter := models.ExecutionListFilter{Query: req.Filter, Statuses: req.Statuses}
	if req.From != "" {
		from, err := parseTimeParam("from", req.From)
		if err != nil {
			return err
		}
		filter.From = from
	}
	if req.To != "" {
		to, err := parseTimeParam("to", req.To)
		if err != nil {
			return err
		}
		filter.To = to
	}
	if !filter.From.IsZero() && !filter.To.IsZero() && !filter.From.Before(filter.To) {
		return wrapError(ErrInvalidInput, "from must be before to", fmt.Errorf("invalid time range"), nil)
	}

	userInfo, err := h.getUserInfo(c)
	if err != nil {
		return wrapError(ErrForbidden, "could not get user info", err, nil)
	}

	executions, pageCount, totalCount, err := h.co.GetAllExecutionSummaryPaginated(c.Request().Context(), namespace, userInfo.ID, filter, req.Count, req.Count*req.Page)
	if err != nil {
		return wrapError(ErrOperationFailed, "could not get all paginated executions", err, nil)
	}

	executionItems := make([]ExecutionSummary, len(executions))
	for i, exec := range executions {
		executionItems[i] = coreExecutionSummaryToExecutionSummary(exec)
	}

	return c.JSON(http.StatusOK, ExecutionsPaginateResponse{
		Executions: executionItems,
		PageCount:  pageCount,
		TotalCount: totalCount,
	})
}

func (h *Handler) HandleGetExecutionStats(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	var req ExecutionStatsRequest
	if err := c.Bind(&req); err != nil {
		return wrapError(ErrInvalidInput, "invalid request", err, nil)
	}

	from, err := parseTimeParam("from", req.From)
	if err != nil {
		return err
	}
	to, err := parseTimeParam("to", req.To)
	if err != nil {
		return err
	}
	if !from.Before(to) {
		return wrapError(ErrInvalidInput, "from must be before to", fmt.Errorf("invalid time range"), nil)
	}
	if to.Sub(from) > maxExecutionStatsRange {
		return wrapError(ErrInvalidInput, "time range cannot exceed 31 days", fmt.Errorf("time range too large"), nil)
	}

	userInfo, err := h.getUserInfo(c)
	if err != nil {
		return wrapError(ErrForbidden, "could not get user info", err, nil)
	}

	stats, err := h.co.GetExecutionStats(c.Request().Context(), namespace, userInfo.ID, from, to)
	if err != nil {
		return wrapError(ErrOperationFailed, "could not get execution stats", err, nil)
	}

	return c.JSON(http.StatusOK, ExecutionStatsResp{
		Completed:       stats.Completed,
		Errored:         stats.Errored,
		Cancelled:       stats.Cancelled,
		Running:         stats.Running,
		Pending:         stats.Pending,
		PendingApproval: stats.PendingApproval,
	})
}

const maxExecutionStatsRange = 32 * 24 * time.Hour

func parseTimeParam(name, value string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, wrapError(ErrInvalidInput, name+" must be an RFC 3339 timestamp", err, nil)
	}
	return t, nil
}

func (h *Handler) HandleGetFlowInputs(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	req := FlowGetReq{FlowID: c.Param("flowID")}
	if err := h.validate.Struct(req); err != nil {
		return wrapError(ErrValidationFailed, fmt.Sprintf("request validation failed: %s", formatValidationErrors(err)), err, nil)
	}

	flow, err := h.co.GetFlowByID(req.FlowID, namespace)
	if err != nil {
		return wrapError(ErrResourceNotFound, "flow not found", err, nil)
	}

	h.logger.Debug("flow input", "input", fmt.Sprintf("%+v", flow.Inputs))

	if err := h.populateRemoteOptions(c, &flow, namespace, nil, false); err != nil {
		return err
	}

	// Cache resolved options so HandleFlowTrigger can validate without re-fetching.
	var optionsRequestID string
	resolved := make(map[string][]string)
	for _, input := range flow.Inputs {
		if input.Type == models.INPUT_TYPE_SELECT && input.RemoteOptions != nil {
			resolved[input.Name] = input.Options
		}
	}
	if len(resolved) > 0 {
		optionsRequestID = h.co.StoreRemoteOptionsCache(resolved)
	}

	inputs := coreFlowInputsToInputs(flow.Inputs)
	for i, input := range flow.Inputs {
		if !input.HasDynamicDefault() {
			continue
		}
		value, err := input.ResolveDefault()
		if err != nil {
			h.logger.Warn("could not resolve input default", "flow", req.FlowID, "input", input.Name, "error", err)
			value = ""
		}
		inputs[i].Default = value
		inputs[i].DefaultDynamic = true
	}

	return c.JSON(http.StatusOK, FlowInputsResp{
		Inputs:           inputs,
		OptionsRequestID: optionsRequestID,
	})
}

func (h *Handler) HandleGetFlowMeta(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	req := FlowGetReq{FlowID: c.Param("flowID")}
	if err := h.validate.Struct(req); err != nil {
		return wrapError(ErrValidationFailed, fmt.Sprintf("request validation failed: %s", formatValidationErrors(err)), err, nil)
	}

	flow, err := h.co.GetFlowByID(req.FlowID, namespace)
	if err != nil {
		return wrapError(ErrResourceNotFound, "flow not found", err, nil)
	}

	if value := c.QueryParam("version"); value != "" {
		version, err := parseVersion(value)
		if err != nil {
			return err
		}
		flow, err = h.co.GetFlowVersion(c.Request().Context(), req.FlowID, namespace, version)
		if err != nil {
			return flowVersionError(err)
		}
	}

	// Get scheduled executions for this flow
	scheduledExecs, err := h.co.GetScheduledExecutionsByFlow(c.Request().Context(), flow.Meta.DBID, namespace)
	if err != nil {
		h.logger.Error("failed to get scheduled executions", "error", err)
		scheduledExecs = []models.ScheduledExecution{}
	}

	meta := coreFlowMetatoFlowMeta(flow.Meta, flow.Schedules)
	actions := coreFlowActionstoFlowActions(flow.Actions)

	// Transform scheduled executions
	scheduledExecutionItems := make([]ScheduledExecution, len(scheduledExecs))
	for i, exec := range scheduledExecs {
		scheduledExecutionItems[i] = ScheduledExecution{
			ExecID:      exec.ExecID,
			ScheduledAt: exec.ScheduledAt.Format(TimeFormat),
		}
	}

	return c.JSON(http.StatusOK, FlowMetaResp{
		Metadata:            meta,
		Actions:             actions,
		ScheduledExecutions: scheduledExecutionItems,
	})
}

func (h *Handler) HandleCreateFlow(c echo.Context) error {
	namespace := c.Param("namespace")
	namespaceID, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	var req FlowCreateReq
	if err := c.Bind(&req); err != nil {
		return wrapError(ErrInvalidInput, "invalid request", err, nil)
	}

	if err := h.validate.Struct(req); err != nil {
		return wrapError(ErrValidationFailed, fmt.Sprintf("request validation failed: %s", formatValidationErrors(err)), err, nil)
	}

	// Convert scheduling requests to model schedules
	var schedules []models.Schedule
	for _, sched := range req.Meta.Schedules {
		schedules = append(schedules, models.Schedule{
			Name:     sched.Name,
			Cron:     sched.Cron,
			Timezone: sched.Timezone,
		})
	}

	flow := models.Flow{
		Meta: models.Metadata{
			ID:              GenerateSlug(req.Meta.Name),
			Name:            req.Meta.Name,
			Description:     req.Meta.Description,
			Prefix:          req.Meta.Prefix,
			Namespace:       namespace,
			AllowOverlap:    req.Meta.AllowOverlap,
			UserSchedulable: req.Meta.UserSchedulable,
			MaxRetries:      req.Meta.MaxRetries,
			ExecutionMode:   models.ExecutionMode(req.Meta.ExecutionMode),
		},
		Inputs:    convertFlowInputsReqToInputs(req.Inputs),
		Actions:   convertFlowActionsReqToActions(req.Actions),
		Notify:    convertNotifyReqToNotify(req.Notifications),
		Schedules: schedules,
	}

	if err := flow.Validate(); err != nil {
		return wrapError(ErrValidationFailed, err.Error(), err, nil)
	}

	if err := h.co.CreateFlow(c.Request().Context(), flow, namespaceID); err != nil {
		return wrapError(ErrOperationFailed, err.Error(), err, nil)
	}

	return c.JSON(http.StatusCreated, FlowCreateResp{
		ID: flow.Meta.ID,
	})
}

func (h *Handler) HandleUpdateFlow(c echo.Context) error {
	namespaceID, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}
	flowID := c.Param("flowID")

	var req FlowUpdateReq
	if err := c.Bind(&req); err != nil {
		return wrapError(ErrInvalidInput, "invalid request", err, nil)
	}

	f, err := h.co.GetFlowByID(flowID, namespaceID)
	if err != nil {
		return wrapError(ErrResourceNotFound, "could not get flow", err, nil)
	}

	var schedules []models.Schedule
	for _, sched := range req.Schedules {
		schedules = append(schedules, models.Schedule{
			Name:     sched.Name,
			Cron:     sched.Cron,
			Timezone: sched.Timezone,
		})
	}

	updatedMeta := f.Meta
	updatedMeta.Prefix = req.Prefix
	updatedMeta.AllowOverlap = req.AllowOverlap
	updatedMeta.UserSchedulable = req.UserSchedulable
	updatedMeta.MaxRetries = req.MaxRetries
	updatedMeta.Description = req.Description
	updatedMeta.ExecutionMode = models.ExecutionMode(req.ExecutionMode)

	flow := models.Flow{
		Meta:      updatedMeta,
		Inputs:    convertFlowInputsReqToInputs(req.Inputs),
		Actions:   convertFlowActionsReqToActions(req.Actions),
		Notify:    convertNotifyReqToNotify(req.Notify),
		Schedules: schedules,
	}

	if err := flow.Validate(); err != nil {
		return wrapError(ErrValidationFailed, err.Error(), err, nil)
	}

	if err := h.co.UpdateFlow(c.Request().Context(), flow, namespaceID); err != nil {
		return wrapError(ErrOperationFailed, err.Error(), err, nil)
	}

	return c.JSON(http.StatusOK, FlowCreateResp{
		ID: flow.Meta.ID,
	})
}

func (h *Handler) HandleDeleteFlow(c echo.Context) error {
	namespaceID, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}
	flowID := c.Param("flowID")

	if err := h.co.DeleteFlow(c.Request().Context(), flowID, namespaceID); err != nil {
		return wrapError(ErrOperationFailed, err.Error(), err, nil)
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) HandleGetFlowConfig(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	f, err := h.co.GetFlowByID(c.Param("flowID"), namespace)
	if err != nil {
		return wrapError(ErrResourceNotFound, "could not get flow", err, nil)
	}

	schedules := make([]Schedule, 0)
	for _, s := range f.Schedules {
		schedules = append(schedules, Schedule{
			Name:     s.Name,
			Cron:     s.Cron,
			Timezone: s.Timezone,
		})
	}

	return c.JSON(http.StatusOK, FlowCreateReq{
		Meta: FlowMeta{
			ID:              f.Meta.ID,
			Name:            f.Meta.Name,
			Description:     f.Meta.Description,
			Prefix:          f.Meta.Prefix,
			Schedules:       schedules,
			AllowOverlap:    f.Meta.AllowOverlap,
			UserSchedulable: f.Meta.UserSchedulable,
			MaxRetries:      f.Meta.MaxRetries,
			ExecutionMode:   string(f.Meta.ExecutionMode),
		},
		Inputs:        convertFlowInputsToInputsReq(f.Inputs),
		Actions:       convertFlowActionsToActionsReq(f.Actions),
		Notifications: convertNotifyToNotifyReq(f.Notify),
	})
}

func (h *Handler) HandleExportFlow(c echo.Context) error {
	namespaceID, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	f, err := h.co.GetFlowByID(c.Param("flowID"), namespaceID)
	if err != nil {
		return wrapError(ErrResourceNotFound, "flow not found", err, nil)
	}

	data, err := models.MarshalFlow(f, models.FlowFormatYAML)
	if err != nil {
		return wrapError(ErrOperationFailed, "could not marshal flow to YAML", err, nil)
	}

	c.Response().Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.yaml"`, f.Meta.ID))
	return c.Blob(http.StatusOK, "application/yaml", data)
}

func (h *Handler) HandleImportFlow(c echo.Context) error {
	namespaceID, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	maxSize := h.config.App.MaxFlowImportSize
	tooLargeMsg := fmt.Sprintf("flow file exceeds maximum size of %dKB", maxSize/1024)

	c.Request().Body = http.MaxBytesReader(c.Response(), c.Request().Body, maxSize+importBodyOverhead)

	file, err := c.FormFile("file")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return wrapError(ErrInvalidInput, tooLargeMsg, err, nil)
		}
		return wrapError(ErrInvalidInput, "flow file is required", err, nil)
	}

	if file.Size > maxSize {
		return wrapError(ErrInvalidInput, tooLargeMsg, nil, nil)
	}

	src, err := file.Open()
	if err != nil {
		return wrapError(ErrInvalidInput, "could not open flow file", err, nil)
	}
	defer src.Close()

	data, err := io.ReadAll(src)
	if err != nil {
		return wrapError(ErrInvalidInput, "could not read flow file", err, nil)
	}

	flow, err := models.UnmarshalFlow(data, core.DetectFlowFormat(file.Filename))
	if err != nil {
		return wrapError(ErrInvalidInput, err.Error(), err, nil)
	}

	flow.Meta.Namespace = c.Param("namespace")
	if flow.Meta.ID == "" {
		flow.Meta.ID = GenerateSlug(flow.Meta.Name)
	}

	if err := flow.Validate(); err != nil {
		return wrapError(ErrValidationFailed, err.Error(), err, nil)
	}

	if err := h.co.CreateFlow(c.Request().Context(), flow, namespaceID); err != nil {
		if errors.Is(err, core.ErrFlowExists) {
			return wrapError(ErrResourceConflict, fmt.Sprintf("a flow with id %s already exists in this namespace", flow.Meta.ID), err, nil)
		}
		return wrapError(ErrOperationFailed, err.Error(), err, nil)
	}

	return c.JSON(http.StatusCreated, FlowCreateResp{ID: flow.Meta.ID})
}

func (h *Handler) HandleCancelExecution(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	execID := c.Param("execID")
	if execID == "" {
		return wrapError(ErrRequiredFieldMissing, "execution ID is required", nil, nil)
	}

	execSummary, err := h.co.GetExecutionSummaryByExecID(c.Request().Context(), execID, namespace)
	if err != nil {
		return wrapError(ErrResourceNotFound, "execution not found", err, nil)
	}

	cancelUser, err := h.getUserInfo(c)
	if err != nil {
		return wrapError(ErrForbidden, "could not get user info", err, nil)
	}

	if err := h.authorizeExecutionView(c.Request().Context(), cancelUser.ID, namespace, execSummary); err != nil {
		return err
	}

	err = h.co.CancelFlowExecution(c.Request().Context(), execID, namespace)
	if err != nil {
		if errors.Is(err, core.ErrInvalidExecutionState) {
			return wrapError(ErrResourceConflict, "execution is not cancellable", err, nil)
		}
		return wrapError(ErrOperationFailed, "failed to cancel execution", err, nil)
	}

	return c.JSON(http.StatusOK, FlowCancellationResp{
		Message: "Cancellation signal sent",
		ExecID:  execID,
	})
}

func (h *Handler) HandleRetryExecution(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	execID := c.Param("execID")
	if execID == "" {
		return wrapError(ErrRequiredFieldMissing, "execution ID is required", nil, nil)
	}

	var req RetryExecutionReq
	if c.Request().ContentLength != 0 {
		if err := c.Bind(&req); err != nil && !errors.Is(err, io.EOF) {
			return wrapError(ErrInvalidInput, "invalid request", err, nil)
		}
	}

	user, err := h.getUserInfo(c)
	if err != nil {
		return wrapError(ErrAuthenticationFailed, "could not get user details", err, nil)
	}

	execSummary, err := h.co.GetExecutionSummaryByExecID(c.Request().Context(), execID, namespace)
	if err != nil {
		return wrapError(ErrResourceNotFound, "execution not found", err, nil)
	}

	if err := h.authorizeExecutionView(c.Request().Context(), user.ID, namespace, execSummary); err != nil {
		return err
	}

	if req.FromAction == "" {
		err = h.co.RetryFlowExecution(c.Request().Context(), execID, user.ID, namespace)
	} else {
		err = h.co.RerunFlowExecutionFromAction(c.Request().Context(), execID, req.FromAction, user.ID, namespace)
	}
	if err != nil {
		if errors.Is(err, core.ErrActionNotFound) {
			return wrapError(ErrInvalidInput, err.Error(), err, nil)
		}
		if errors.Is(err, core.ErrInvalidExecutionState) {
			return wrapError(ErrResourceConflict, "execution is not retryable", err, nil)
		}
		return wrapError(ErrOperationFailed, err.Error(), err, nil)
	}

	return c.NoContent(http.StatusCreated)
}

var namespaceRoleWeight = map[models.NamespaceRole]int{
	models.NamespaceRoleUser:     1,
	models.NamespaceRoleOperator: 2,
	models.NamespaceRoleReviewer: 3,
	models.NamespaceRoleAdmin:    4,
}

func (h *Handler) authorizeExecutionView(ctx context.Context, userID, namespaceID string, exec models.ExecutionSummary) error {
	restricted, err := h.isUserOnly(ctx, userID, namespaceID)
	if err != nil {
		return wrapError(ErrOperationFailed, "could not determine user role", err, nil)
	}
	if restricted && exec.TriggeredByID != userID {
		return wrapError(ErrForbidden, "insufficient permissions", nil, nil)
	}

	flow, err := h.co.GetFlowByID(exec.FlowID, namespaceID)
	if err != nil {
		return wrapError(ErrResourceNotFound, "flow not found", err, nil)
	}

	allowed, err := h.co.CheckPermission(ctx, userID, core.FlowDomain(namespaceID, flow.Meta.Prefix), models.ResourceFlow, models.RBACActionView)
	if err != nil {
		return wrapError(ErrOperationFailed, "could not check permissions", err, nil)
	}
	if !allowed {
		return wrapError(ErrForbidden, "insufficient permissions", nil, nil)
	}
	return nil
}

// isUserOnly returns true if the caller's effective namespace role is user.
// It takes the highest role across all memberships (direct and group) to handle cases
// where a user has multiple roles in the same namespace.
func (h *Handler) isUserOnly(ctx context.Context, userID, namespaceID string) (bool, error) {
	namespaces, err := h.co.GetUserNamespaces(ctx, userID)
	if err != nil {
		return false, err
	}
	best := 0
	for _, ns := range namespaces {
		if ns.Namespace.ID == namespaceID {
			if w := namespaceRoleWeight[ns.Role]; w > best {
				best = w
			}
		}
	}
	if best == 0 {
		return true, nil // no role found — treat as restricted
	}
	return best == namespaceRoleWeight[models.NamespaceRoleUser], nil
}
