package acceptclaimsres

type CreateClaimResponse struct {
    ID                  string `json:"id"`
    Status              string `json:"status"`
    Version             int    `json:"version"`
    UserRequestRevision string `json:"user_request_revision"`
    SkipClientNotify    bool   `json:"skip_client_notify"`
}
