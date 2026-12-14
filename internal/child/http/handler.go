package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nekogravitycat/court-booking-backend/internal/auth"
	"github.com/nekogravitycat/court-booking-backend/internal/child"
	"github.com/nekogravitycat/court-booking-backend/internal/pkg/request"
	"github.com/nekogravitycat/court-booking-backend/internal/pkg/response"
)

type Handler struct {
	service child.Service
}

func NewHandler(service child.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(c *gin.Context) {
	var body CreateChildRequest
	if !request.BindJSON(c, &body) {
		return
	}
	out, err := h.service.Create(c.Request.Context(), auth.GetUserID(c),
		child.CreateRequest{Name: body.Name, BirthDate: body.BirthDate, Gender: body.Gender})
	if err != nil {
		response.Error(c, err)
		return
	}
	c.JSON(http.StatusCreated, NewChildResponse(out))
}

func (h *Handler) List(c *gin.Context) {
	children, err := h.service.List(c.Request.Context(), auth.GetUserID(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	items := make([]ChildResponse, len(children))
	for i, it := range children {
		items[i] = NewChildResponse(it)
	}
	// The collection is bounded by child.MaxPerUser and returned in one page.
	c.JSON(http.StatusOK, response.NewPageResponse(items, 1, child.MaxPerUser, len(items)))
}

func (h *Handler) Get(c *gin.Context) {
	var uri ChildURI
	if !request.BindURI(c, &uri) {
		return
	}
	out, err := h.service.Get(c.Request.Context(), auth.GetUserID(c), uri.ID)
	if err != nil {
		response.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, NewChildResponse(out))
}

func (h *Handler) Update(c *gin.Context) {
	var uri ChildURI
	if !request.BindURI(c, &uri) {
		return
	}
	var body UpdateChildRequest
	if !request.BindJSON(c, &body) {
		return
	}
	out, err := h.service.Update(c.Request.Context(), auth.GetUserID(c), uri.ID,
		child.UpdateRequest{Name: body.Name, BirthDate: body.BirthDate, Gender: body.Gender})
	if err != nil {
		response.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, NewChildResponse(out))
}

func (h *Handler) Delete(c *gin.Context) {
	var uri ChildURI
	if !request.BindURI(c, &uri) {
		return
	}
	if err := h.service.Delete(c.Request.Context(), auth.GetUserID(c), uri.ID); err != nil {
		response.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListSkillLevels(c *gin.Context) {
	var uri ChildURI
	if !request.BindURI(c, &uri) {
		return
	}
	levels, err := h.service.ListSkillLevels(c.Request.Context(), auth.GetUserID(c), uri.ID)
	if err != nil {
		response.Error(c, err)
		return
	}
	items := make([]SkillLevelResponse, len(levels))
	for i, l := range levels {
		items[i] = NewSkillLevelResponse(l)
	}
	// The collection is bounded by the sport catalog and returned in one page.
	c.JSON(http.StatusOK, response.NewPageResponse(items, 1, max(1, len(items)), len(items)))
}

func (h *Handler) SetSkillLevel(c *gin.Context) {
	var uri ChildSportURI
	if !request.BindURI(c, &uri) {
		return
	}
	var body SetSkillLevelBody
	if !request.BindJSON(c, &body) {
		return
	}
	level, err := h.service.SetSkillLevel(c.Request.Context(), auth.GetUserID(c), uri.ID, uri.SportID, body.SkillLevel)
	if err != nil {
		response.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, NewSkillLevelResponse(level))
}

func (h *Handler) DeleteSkillLevel(c *gin.Context) {
	var uri ChildSportURI
	if !request.BindURI(c, &uri) {
		return
	}
	if err := h.service.DeleteSkillLevel(c.Request.Context(), auth.GetUserID(c), uri.ID, uri.SportID); err != nil {
		response.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
