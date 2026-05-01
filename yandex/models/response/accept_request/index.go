package accept

// ───────────── Response ─────────────

type ClaimAcceptResponse struct {
    ID                 string `json:"id"`
    Status             ClaimStatus `json:"status"`
    Version            int64  `json:"version"`
    UserRequestRevision string `json:"user_request_revision"`
    SkipClientNotify   bool   `json:"skip_client_notify"`
}

// ───────────── Enums ─────────────

type ClaimStatus string

const (
    ClaimStatusNew                     ClaimStatus = "new"
    ClaimStatusEstimating              ClaimStatus = "estimating"
    ClaimStatusEstimatingFailed        ClaimStatus = "estimating_failed"
    ClaimStatusReadyForApproval         ClaimStatus = "ready_for_approval"
    ClaimStatusAccepted                 ClaimStatus = "accepted"
    ClaimStatusPerformerLookup           ClaimStatus = "performer_lookup"
    ClaimStatusPerformerDraft            ClaimStatus = "per­former_draft"
    ClaimStatusPerformerFound             ClaimStatus = "performer_found"
    ClaimStatusPerformerNotFound           ClaimStatus = "performer_not_found"
    ClaimStatusPickupArrived               ClaimStatus = "pickup_arrived"
    ClaimStatusReadyForPickupConfirmation      ClaimStatus = "ready_for_pickup_confirmation"
    ClaimStatusPickedUp                     ClaimStatus = "pickuped"
    ClaimStatusDeliveryArrived                ClaimStatus = "delivery_arrived"
    ClaimStatusReadyForDeliveryConfirmation     ClaimStatus = "ready_for_delivery_confirmation"
    ClaimStatusDelivered                        ClaimStatus = "delivered"
    ClaimStatusDeliveredFinish                   ClaimStatus = "delivered_finish"
    ClaimStatusReturning                          ClaimStatus = "returning"
    ClaimStatusReturnArrived                       ClaimStatus = "return_arrived"
    ClaimStatusReadyForReturnConfirmation            ClaimStatus = "ready_for_return_confirmation"
    ClaimStatusReturned                             ClaimStatus = "returned"
    ClaimStatusReturnedFinish                         ClaimStatus = "returned_finish"
    ClaimStatusFailed                                 ClaimStatus = "failed"
    ClaimStatusCancelled                              ClaimStatus = "cancelled"
    ClaimStatusCancelledWithPayment                   ClaimStatus = "cancelled_with_payment"
    ClaimStatusCancelledByTaxi                         ClaimStatus = "cancelled_by_taxi"
    ClaimStatusCancelledWithItemsOnHands               ClaimStatus = "cancelled_with_items_on_hands"
)