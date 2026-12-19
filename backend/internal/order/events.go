package order

import (
	"context"
	"encoding/json"

	"ecommerce-core/backend/internal/db/gen"
)

// Jenis order_events.event_type (PLAN.md bagian 6.6).
const (
	EventOrderCreated       = "order_created"
	EventPaymentPaid        = "payment_paid"
	EventPaymentFailed      = "payment_failed"
	EventPaymentExpired     = "payment_expired"
	EventPaymentAfterCancel = "payment_after_cancel"
	EventOrderCancelled     = "order_cancelled"
	EventShipmentCreated    = "shipment_created"
	EventShipmentInTransit  = "shipment_in_transit"
	EventShipmentFailed     = "shipment_failed"
	EventOrderDelivered     = "order_delivered"
	EventRefundCreated      = "refund_created"
	EventRefundSucceeded    = "refund_succeeded"
	EventRefundFailed       = "refund_failed"
	EventStockRestocked     = "stock_restocked"
	EventReturnRequested    = "return_requested"
	EventReturnApproved     = "return_approved"
	EventReturnRejected     = "return_rejected"
	EventReturnCancelled    = "return_cancelled"
	EventReturnShippedBack  = "return_shipped_back"
	EventReturnReceived     = "return_received"
	EventReturnRefunded     = "return_refunded"
)

// AddEvent mencatat event order. data nil disimpan sebagai objek kosong.
func AddEvent(ctx context.Context, q *gen.Queries, orderID int64, typ string, data map[string]any) error {
	if data == nil {
		data = map[string]any{}
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return q.InsertOrderEvent(ctx, gen.InsertOrderEventParams{OrderID: orderID, EventType: typ, Data: raw})
}
