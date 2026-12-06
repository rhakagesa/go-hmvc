package app

import (
	"github.com/gin-gonic/gin"

	"github.com/rhakagesa/go-hmvc/internal/access"
)

// NavMenu adalah item menu sidebar yang boleh diakses user.
type NavMenu struct {
	Code  string
	Label string
	Icon  string
	URL   string
}

// NavGroup adalah grup menu sidebar.
type NavGroup struct {
	Code  string
	Label string
	Menus []NavMenu
}

// NavGroups mengembalikan menu sidebar yang boleh diakses user (permission OPEN).
func (h *BaseHandler) NavGroups(c *gin.Context) []NavGroup {
	out := []NavGroup{}
	for _, g := range access.Groups() {
		ng := NavGroup{Code: g.Code, Label: g.Label}
		for _, m := range access.Menus() {
			if m.Group != g.Code {
				continue
			}
			if !Can(c, m.Code, "OPEN") {
				continue
			}
			ng.Menus = append(ng.Menus, NavMenu{Code: m.Code, Label: m.Label, Icon: m.Icon, URL: m.URL})
		}
		if len(ng.Menus) > 0 {
			out = append(out, ng)
		}
	}
	return out
}
