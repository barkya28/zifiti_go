package handlers

import (
	"encoding/json"
	"net/http"
	"zifiti/internal/config"
)

// GreetHandler serves greet/dashboard (converted from DMMZfship::greet, zfGreet.html).
type GreetHandler struct {
	cfg *config.Config
}

// NewGreetHandler creates a greet handler.
func NewGreetHandler(cfg *config.Config) *GreetHandler {
	return &GreetHandler{cfg: cfg}
}

// GreetResponse mirrors zfGreet.html sections: pick lists, reports, drop window, site orders.
type GreetResponse struct {
	Title       string   `json:"title"`
	DropWindow  bool     `json:"drop_window"`  // IF_ZF_DROP - sys time 11:00-11:30 or 14:30-14:59
	SysTime     string   `json:"sys_time,omitempty"`
	SiteOrdCnt  int      `json:"site_ord_count,omitempty"` // FRSH_SHIP_ORD_LIST_VU count
	ShowAdmin   bool     `json:"show_admin"`
	ShowEmpAdmin bool   `json:"show_emp_admin"`
	Links       GreetLinks `json:"links"`
}

// GreetLinks mirrors zfGreet.html links (ZFSHIP_CGI act=...).
type GreetLinks struct {
	PickListSmall   string `json:"pick_list_small"`
	PickListAmazon  string `json:"pick_list_amazon"`
	PickListAll     string `json:"pick_list_all"`
	PickListSite    string `json:"pick_list_site,omitempty"`
	PickListDoorDash string `json:"pick_list_doordash"`
	// Reports, invoice, etc. can be added as conversion continues
}

// Greet returns dashboard data for the React front (replaces zfGreet.html template).
func (h *GreetHandler) Greet(w http.ResponseWriter, r *http.Request) {
	// TODO: compute drop window from SYS_TIME_VU; query FRSH_SHIP_ORD_LIST_VU for count
	// TODO: check ADMIN_LOGINS / EMP_ADMIN_LOGINS from session email
	resp := GreetResponse{
		Title:       "ZF",
		DropWindow:  false,
		SysTime:     "",
		SiteOrdCnt:  0,
		ShowAdmin:   false,
		ShowEmpAdmin: false,
		Links: GreetLinks{
			PickListSmall:    "/api/act/vrtSelPickList?FORMAT=small",
			PickListAmazon:   "/api/act/vrtSelPickList?CHNL_TYPE=ZAZ",
			PickListAll:      "/api/act/vrtSelPickList",
			PickListDoorDash: "/api/act/ddPickList",
		},
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
