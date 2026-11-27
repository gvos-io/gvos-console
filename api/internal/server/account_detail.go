// Account detail aggregation (FR-ACCT-004): fans out to core for
// the account, recent CDRs, and package usage in one BFF call so the
// detail page loads without three round trips from the browser.
package server

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gvos-io/gvos-console/api/internal/httpx"
)

func (a *App) AccountDetail(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "account id required")
		return
	}
	rid := httpx.RequestIDFrom(r.Context())

	// 1) account row (from the list, client-filtered server-side).
	accountResp, accountErr := a.core.GetJSON(r.Context(),
		fmt.Sprintf("/v1/admin/accounts"), rid)
	// 2) recent CDRs (first page).
	cdrResp, cdrErr := a.core.GetJSON(r.Context(),
		"/v1/admin/cdrs?limit=50&account_id="+id, rid)
	// 3) package usage.
	pkgResp, pkgErr := a.core.GetJSON(r.Context(),
		"/v1/admin/packages/usage?account_id="+id, rid)

	// The account must resolve; CDR/usage may fail independently.
	if accountErr != nil {
		httpx.CoreUnavailable(w, accountErr)
		return
	}

	var account any
	if accountResp.Status == http.StatusOK {
		var list struct {
			Items    []map[string]any `json:"items"`
			Accounts []map[string]any `json:"accounts"`
		}
		if json.Unmarshal(accountResp.Body, &list) == nil {
			pool := list.Items
			if len(pool) == 0 {
				pool = list.Accounts
			}
			for _, item := range pool {
				if fmt.Sprint(item["id"]) == id {
					account = item
					break
				}
			}
		}
	}
	if account == nil {
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "no account "+id)
		return
	}

	detail := map[string]any{
		"account":         account,
		"cdrs":            nil,
		"package_usage":   nil,
		"cdrs_error":      "",
		"package_error":   "",
	}
	if cdrErr != nil {
		detail["cdrs_error"] = coreErrCode(cdrErr)
	} else if cdrResp.Status == http.StatusOK {
		detail["cdrs"] = json.RawMessage(cdrResp.Body)
	} else {
		detail["cdrs_error"] = "CORE_ERROR"
	}
	if pkgErr != nil {
		detail["package_error"] = coreErrCode(pkgErr)
	} else if pkgResp.Status == http.StatusOK {
		detail["package_usage"] = json.RawMessage(pkgResp.Body)
	} else {
		detail["package_error"] = "CORE_ERROR"
	}

	httpx.WriteJSON(w, http.StatusOK, detail)
}
