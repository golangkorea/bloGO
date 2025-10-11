package contenthandler

import (
	"net/http"

	"github.com/golangkorea/bloGO/internal/content"
	"github.com/labstack/echo"
)

type ContentHandler struct {
    store *content.Store
}

func NewContentHandler(store *content.Store) *ContentHandler { return &ContentHandler{store: store} }

func (h *ContentHandler) SetupRoutes(e *echo.Echo) {
    e.GET("/api/posts", h.List)
    e.GET("/api/posts/:slug", h.Get)
}

func (h *ContentHandler) List(c echo.Context) error {
    if h.store == nil {
        return c.JSON(http.StatusOK, []content.PostMeta{})
    }
    return c.JSON(http.StatusOK, h.store.ListPosts())
}

func (h *ContentHandler) Get(c echo.Context) error {
    slug := c.Param("slug")
    if h.store != nil {
        if post, ok := h.store.GetPost(slug); ok {
            return c.JSON(http.StatusOK, post)
        }
    }
    return c.NoContent(http.StatusNotFound)
}


