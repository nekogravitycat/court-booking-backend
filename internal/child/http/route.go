package http

import "github.com/gin-gonic/gin"

// RegisterRoutes wires the caller's own children endpoints.
func RegisterRoutes(g *gin.RouterGroup, h *Handler, authMiddleware gin.HandlerFunc) {
	children := g.Group("/me/children", authMiddleware)
	{
		children.GET("", h.List)
		children.POST("", h.Create)
		children.GET("/:id", h.Get)
		children.PATCH("/:id", h.Update)
		children.DELETE("/:id", h.Delete)
		children.GET("/:id/skill-levels", h.ListSkillLevels)
		children.PUT("/:id/skill-levels/:sport_id", h.SetSkillLevel)
		children.DELETE("/:id/skill-levels/:sport_id", h.DeleteSkillLevel)
	}
}
