package handlers

import (
	"fmt"
	"net/http"

	"github.com/cvhariharan/flowctl/internal/core/models"
	"github.com/labstack/echo/v4"
)

func (h *Handler) HandleCreateNamespace(c echo.Context) error {
	var req NamespaceReq
	if err := c.Bind(&req); err != nil {
		return wrapError(ErrInvalidInput, "could not decode request", err, nil)
	}

	if err := h.validate.Struct(req); err != nil {
		return wrapError(ErrValidationFailed, fmt.Sprintf("request validation failed: %s", formatValidationErrors(err)), err, nil)
	}

	namespace := &models.Namespace{
		Name: req.Name,
	}

	created, err := h.co.CreateNamespace(c.Request().Context(), namespace)
	if err != nil {
		return wrapError(ErrOperationFailed, "could not create namespace", err, nil)
	}

	return c.JSON(http.StatusCreated, coreNamespaceToNamespaceResp(created))
}

func (h *Handler) HandleGetNamespace(c echo.Context) error {
	namespaceID := c.Param("namespaceID")
	if namespaceID == "" {
		return wrapError(ErrRequiredFieldMissing, "namespace ID cannot be empty", fmt.Errorf("namespace ID is empty"), nil)
	}

	namespace, err := h.co.GetNamespaceByID(c.Request().Context(), namespaceID)
	if err != nil {
		return wrapError(ErrResourceNotFound, "namespace not found", err, nil)
	}

	return c.JSON(http.StatusOK, coreNamespaceToNamespaceResp(namespace))
}

func (h *Handler) HandleListNamespaces(c echo.Context) error {
	var req PaginateRequest
	if err := c.Bind(&req); err != nil {
		return wrapError(ErrInvalidInput, "could not decode request", err, nil)
	}

	if req.Page < 0 || req.Count < 0 {
		return wrapError(ErrInvalidPagination, "invalid pagination parameters", nil, nil)
	}

	if req.Page > 0 {
		req.Page -= 1
	}

	if req.Count == 0 {
		req.Count = CountPerPage
	}

	userInfo, err := h.getUserInfo(c)
	if err != nil {
		return wrapError(ErrAuthenticationFailed, "could not get user details", err, nil)
	}

	namespaces, pageCount, totalCount, err := h.co.ListNamespaces(c.Request().Context(), userInfo.ID, req.Filter, req.Count, req.Count*req.Page)
	if err != nil {
		return wrapError(ErrOperationFailed, "could not list namespaces", err, nil)
	}

	return c.JSON(http.StatusOK, NamespacesPaginateResponse{
		Namespaces: coreNamespaceArrayToNamespaceRespArray(namespaces),
		PageCount:  pageCount,
		TotalCount: totalCount,
	})
}

func (h *Handler) HandleUpdateNamespace(c echo.Context) error {
	namespaceID := c.Param("namespaceID")
	if namespaceID == "" {
		return wrapError(ErrRequiredFieldMissing, "namespace ID cannot be empty", nil, nil)
	}

	var req NamespaceReq
	if err := c.Bind(&req); err != nil {
		return wrapError(ErrInvalidInput, "could not decode request", err, nil)
	}

	if err := h.validate.Struct(req); err != nil {
		return wrapError(ErrValidationFailed, fmt.Sprintf("request validation failed: %s", formatValidationErrors(err)), err, nil)
	}

	namespace := &models.Namespace{
		Name: req.Name,
	}

	updated, err := h.co.UpdateNamespace(c.Request().Context(), namespaceID, *namespace)
	if err != nil {
		return wrapError(ErrOperationFailed, "could not update namespace", err, nil)
	}

	return c.JSON(http.StatusOK, coreNamespaceToNamespaceResp(updated))
}

func (h *Handler) HandleDeleteNamespace(c echo.Context) error {
	namespaceID := c.Param("namespaceID")
	if namespaceID == "" {
		return wrapError(ErrRequiredFieldMissing, "namespace ID cannot be empty", nil, nil)
	}

	err := h.co.DeleteNamespace(c.Request().Context(), namespaceID)
	if err != nil {
		return wrapError(ErrOperationFailed, "could not delete namespace", err, nil)
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) HandleAddNamespaceMember(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	var req NamespaceMemberReq
	if err := c.Bind(&req); err != nil {
		return wrapError(ErrInvalidInput, "could not decode request", err, nil)
	}

	if err := h.validate.Struct(req); err != nil {
		return wrapError(ErrValidationFailed, fmt.Sprintf("request validation failed: %s", formatValidationErrors(err)), err, nil)
	}

	role := models.NamespaceRole(req.Role)
	err := h.co.AssignNamespaceRole(c.Request().Context(), req.SubjectID, req.SubjectType, namespace, role)
	if err != nil {
		return wrapError(ErrOperationFailed, "could not assign role", err, nil)
	}

	return c.NoContent(http.StatusOK)
}

func (h *Handler) HandleGetNamespaceMembers(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	members, err := h.co.GetNamespaceMembers(c.Request().Context(), namespace)
	if err != nil {
		return wrapError(ErrOperationFailed, "could not get namespace members", err, nil)
	}

	return c.JSON(http.StatusOK, coreNamespaceMembersToResp(members))
}

func (h *Handler) HandleUpdateNamespaceMember(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	membershipID := c.Param("membershipID")
	if membershipID == "" {
		return wrapError(ErrRequiredFieldMissing, "membership ID cannot be empty", nil, nil)
	}

	var req UpdateNamespaceMemberReq
	if err := c.Bind(&req); err != nil {
		return wrapError(ErrInvalidInput, "could not decode request", err, nil)
	}

	if err := h.validate.Struct(req); err != nil {
		return wrapError(ErrValidationFailed, fmt.Sprintf("request validation failed: %s", formatValidationErrors(err)), err, nil)
	}

	role := models.NamespaceRole(req.Role)
	err := h.co.UpdateNamespaceMember(c.Request().Context(), membershipID, namespace, role)
	if err != nil {
		return wrapError(ErrOperationFailed, "could not update namespace member", err, nil)
	}

	return c.NoContent(http.StatusOK)
}

func (h *Handler) HandleRemoveNamespaceMember(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	membershipID := c.Param("membershipID")
	if membershipID == "" {
		return wrapError(ErrRequiredFieldMissing, "subject ID cannot be empty", nil, nil)
	}

	err := h.co.RemoveNamespaceMember(c.Request().Context(), membershipID, namespace)
	if err != nil {
		return wrapError(ErrOperationFailed, "could not remove namespace member", err, nil)
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) HandleGetMemberGroups(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	membershipID := c.Param("membershipID")
	if membershipID == "" {
		return wrapError(ErrRequiredFieldMissing, "membership ID cannot be empty", nil, nil)
	}

	prefixes, err := h.co.GetMemberPrefixes(c.Request().Context(), namespace, membershipID)
	if err != nil {
		return wrapError(ErrOperationFailed, "could not get member groups", err, nil)
	}

	groups := make([]FlowGroupResp, 0, len(prefixes))
	for _, p := range prefixes {
		groups = append(groups, FlowGroupResp{
			ID:          p.ID,
			Prefix:      p.Name,
			Description: p.Description,
		})
	}

	return c.JSON(http.StatusOK, FlowGroupsResponse{Groups: groups})
}

func (h *Handler) HandleGrantGroupAccess(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	membershipID := c.Param("membershipID")
	if membershipID == "" {
		return wrapError(ErrRequiredFieldMissing, "membership ID cannot be empty", nil, nil)
	}

	var req GroupAccessReq
	if err := c.Bind(&req); err != nil {
		return wrapError(ErrInvalidInput, "could not decode request", err, nil)
	}

	if err := h.validate.Struct(req); err != nil {
		return wrapError(ErrValidationFailed, fmt.Sprintf("request validation failed: %s", formatValidationErrors(err)), err, nil)
	}

	if err := h.co.GrantPrefixAccessForMember(c.Request().Context(), namespace, membershipID, req.Prefix); err != nil {
		return wrapError(ErrOperationFailed, "could not grant group access", err, nil)
	}

	return c.NoContent(http.StatusOK)
}

func (h *Handler) HandleRevokeGroupAccess(c echo.Context) error {
	namespace, ok := c.Get("namespace").(string)
	if !ok {
		return wrapError(ErrRequiredFieldMissing, "could not get namespace", nil, nil)
	}

	membershipID := c.Param("membershipID")
	if membershipID == "" {
		return wrapError(ErrRequiredFieldMissing, "membership ID cannot be empty", nil, nil)
	}

	group := c.Param("group")
	if group == "" {
		return wrapError(ErrRequiredFieldMissing, "group cannot be empty", nil, nil)
	}

	if err := h.co.RevokePrefixAccessForMember(c.Request().Context(), namespace, membershipID, group); err != nil {
		return wrapError(ErrOperationFailed, "could not revoke group access", err, nil)
	}

	return c.NoContent(http.StatusNoContent)
}
