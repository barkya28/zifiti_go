package handlers

import (
	"encoding/json"
	"net/http"
	"zifiti/internal/config"
)

// PriceLabHandler handles price label actions (converted from DMMZfship::priceLab in zf.cxx).
type PriceLabHandler struct {
	cfg *config.Config
}

// NewPriceLabHandler creates a price lab handler.
func NewPriceLabHandler(cfg *config.Config) *PriceLabHandler {
	return &PriceLabHandler{cfg: cfg}
}

// PriceLabRequest mirrors C++ _cgiVars: act, SIZE, LAB_TYPE, AISLE, ITEM_CODES, subAct.
type PriceLabRequest struct {
	Act       string `json:"act"`        // reachinLab | produceLab | priceLab
	Size      string `json:"size"`       // 4x6
	LabType   string `json:"lab_type"`   // M = multi
	Aisle     string `json:"aisle"`
	ItemCodes string `json:"item_codes"` // newline or comma separated
	SubAct    string `json:"sub_act"`
}

// PriceLabResponse returns generated label data or print payload.
type PriceLabResponse struct {
	OK    bool     `json:"ok"`
	IDs   []string `json:"ids,omitempty"`
	Error string   `json:"error,omitempty"`
}

// PriceLab handles GET/POST for priceLab, reachinLab, produceLab.
func (h *PriceLabHandler) PriceLab(w http.ResponseWriter, r *http.Request) {
	// TODO: parse form or JSON; query ZF_ITEM_INFO_VU, SELLER_ITEM; insert ZF_PRICE_LAB
	// For conversion stub, return structure only
	resp := PriceLabResponse{OK: true}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
