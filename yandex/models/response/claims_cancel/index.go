package claimscancel

// CancelClaimRequest — тело запроса для отмены заявки  
type CancelClaimRequest struct {  
    Version     int64       `json:"version"`       // версия заявки, которую отменяем :contentReference[oaicite:1]{index=1}  
    CancelState CancelState `json:"cancel_state"`  // тип отмены: free или paid :contentReference[oaicite:2]{index=2}  
}  

// CancelClaimResponse — ответ на успешную отмену заявки  
type CancelClaimResponse struct {  
    ID                  string      `json:"id"`                    // ID заявки, которая отменена :contentReference[oaicite:3]{index=3}  
    Status              ClaimStatus `json:"status"`                // новый статус заявки (например, cancelled или cancelled_with_payment) :contentReference[oaicite:4]{index=4}  
    Version             int64       `json:"version"`               // новая версия после отмены :contentReference[oaicite:5]{index=5}  
    UserRequestRevision *string     `json:"user_request_revision,omitempty"` // ревизия запроса, если возвращается :contentReference[oaicite:6]{index=6}  
    SkipClientNotify    *bool       `json:"skip_client_notify,omitempty"` // флаг, нужно ли уведомить клиента :contentReference[oaicite:7]{index=7}  
}  

// CancelState — тип отмены (free или paid)  
type CancelState string  

const (  
    CancelStateFree CancelState = "free"   // бесплатная отмена :contentReference[oaicite:8]{index=8}  
    CancelStatePaid CancelState = "paid"   // платная отмена :contentReference[oaicite:9]{index=9}  
)  

type ClaimStatus string

const (
    ClaimStatusNew                          ClaimStatus = "new"                          // новая заявка
    ClaimStatusEstimating                   ClaimStatus = "estimating"                   // расчёт стоимости
    ClaimStatusEstimatingFailed             ClaimStatus = "estimating_failed"            // ошибка расчёта
    ClaimStatusReadyForApproval             ClaimStatus = "ready_for_approval"           // готова к утверждению
    ClaimStatusAccepted                      ClaimStatus = "accepted"                     // принята
    ClaimStatusPerformerLookup               ClaimStatus = "performer_lookup"            // поиск курьера
    ClaimStatusPerformerDraft                ClaimStatus = "performer_draft"             // черновик исполнителя
    ClaimStatusPerformerFound                ClaimStatus = "performer_found"             // исполнитель найден
    ClaimStatusPerformerNotFound             ClaimStatus = "performer_not_found"         // исполнитель не найден
    ClaimStatusPickupArrived                 ClaimStatus = "pickup_arrived"              // курьер прибыл на точку забора
    ClaimStatusReadyForPickupConfirmation    ClaimStatus = "ready_for_pickup_confirmation" // готово к подтверждению забора
    ClaimStatusPickedUp                      ClaimStatus = "pickuped"                     // забрано
    ClaimStatusDeliveryArrived               ClaimStatus = "delivery_arrived"            // курьер прибыл к получателю
    ClaimStatusReadyForDeliveryConfirmation  ClaimStatus = "ready_for_delivery_confirmation" // готово к подтверждению доставки
    ClaimStatusDelivered                     ClaimStatus = "delivered"                    // доставлено
    ClaimStatusDeliveredFinish               ClaimStatus = "delivered_finish"             // доставка завершена
    ClaimStatusReturning                     ClaimStatus = "returning"                    // возврат
    ClaimStatusReturnArrived                 ClaimStatus = "return_arrived"               // возврат прибыл
    ClaimStatusReadyForReturnConfirmation    ClaimStatus = "ready_for_return_confirmation" // готово к подтверждению возврата
    ClaimStatusReturned                      ClaimStatus = "returned"                     // возвращено
    ClaimStatusReturnedFinish                ClaimStatus = "returned_finish"              // возврат завершён
    ClaimStatusFailed                        ClaimStatus = "failed"                       // ошибка
    ClaimStatusCancelled                     ClaimStatus = "cancelled"                    // отменено
    ClaimStatusCancelledWithPayment          ClaimStatus = "cancelled_with_payment"       // отменено с оплатой
    ClaimStatusCancelledByTaxi               ClaimStatus = "cancelled_by_taxi"            // отменено службой такси
    ClaimStatusCancelledWithItemsOnHands     ClaimStatus = "cancelled_with_items_on_hands" // отменено с сохранением товаров
)