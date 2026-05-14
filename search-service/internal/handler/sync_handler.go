package handler

import (
	"encoding/json"
	"net/http"
)

// SyncHandler handles manual sync trigger requests.
type SyncHandler struct {
	syncService Syncer
}

// NewSyncHandler creates a new SyncHandler.
func NewSyncHandler(syncService Syncer) *SyncHandler {
	return &SyncHandler{syncService: syncService}
}

type syncResponse struct {
	Results []syncProviderResult `json:"results"`
}

type syncProviderResult struct {
	Provider string `json:"provider"`
	Count    int    `json:"count"`
	Error    string `json:"error,omitempty"`
}

// HandleSync triggers a full provider fetch and store.
func (h *SyncHandler) HandleSync(w http.ResponseWriter, r *http.Request) {
	result, err := h.syncService.FetchAndStore(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	resp := syncResponse{}
	for _, r := range result.Results {
		pr := syncProviderResult{
			Provider: r.ProviderName,
			Count:    r.Count,
		}
		if r.Err != nil {
			pr.Error = r.Err.Error()
		}
		resp.Results = append(resp.Results, pr)
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}