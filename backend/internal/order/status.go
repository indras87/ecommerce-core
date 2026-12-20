// Package order berisi aturan status, perhitungan total, pencatat event dan operasi order.
package order

import (
	"errors"
	"fmt"
)

type Status string

const (
	PendingPayment Status = "pending_payment"
	Paid           Status = "paid"
	Shipped        Status = "shipped"
	Delivered      Status = "delivered"
	Cancelled      Status = "cancelled"
	Refunded       Status = "refunded"
)

var ErrInvalidTransition = errors.New("transisi status order tidak valid")

// transitions adalah satu-satunya tempat aturan transisi order (PLAN.md bagian 6.1).
// cancelled hanya dari pending_payment; "batalkan & refund" menghasilkan refunded.
var transitions = map[Status][]Status{
	PendingPayment: {Paid, Cancelled},
	Paid:           {Shipped, Refunded},
	Shipped:        {Delivered, Refunded},
	Delivered:      {Refunded},
}

func CanTransition(from, to Status) bool {
	for _, next := range transitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

// Transition mengembalikan nil jika from → to diizinkan; selain itu error yang membungkus ErrInvalidTransition.
func Transition(from, to Status) error {
	if !CanTransition(from, to) {
		return fmt.Errorf("%w: %s → %s", ErrInvalidTransition, from, to)
	}
	return nil
}

// ValidStatus melaporkan apakah s adalah salah satu status order yang dikenal.
func ValidStatus(s string) bool {
	switch Status(s) {
	case PendingPayment, Paid, Shipped, Delivered, Cancelled, Refunded:
		return true
	}
	return false
}
