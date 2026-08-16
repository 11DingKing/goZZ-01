package booking_test

import (
	"testing"
	"time"

	"arcticdispatch/internal/booking"
	"arcticdispatch/internal/domain"
	"arcticdispatch/internal/store"
)

// TestCancelAfterWaitlistPromotionKeepsBookingCancelled walks the full contention
// path on a voyage with a single refrigerated slot: the first customer lets the
// payment window lapse, the waitlisted customer is promoted and pays, and is then
// cancelled. The cancellation must stick and the slot must become bookable again.
func TestCancelAfterWaitlistPromotionKeepsBookingCancelled(t *testing.T) {
	st, svc, clk := newBookingEnv(t, 50*time.Millisecond)
	seed(t, st, func(d *store.Data) {
		d.Cargo["C1"] = &domain.Cargo{ID: "C1", Type: domain.CargoEnergyStorage, TempConfirmed: true}
		d.Cargo["C2"] = &domain.Cargo{ID: "C2", Type: domain.CargoPowerBattery, TempConfirmed: true}
		d.Voyages["V1"] = voyageAt(clk, "V1", 1, 0) // exactly one refrigerated slot
	})

	first, err := svc.CreateBooking(booking.CreateBookingReq{
		SalesManagerID: "S1", CargoID: "C1", VoyageID: "V1",
		SlotType: domain.SlotRefrigerated, Quantity: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.CreateBooking(booking.CreateBookingReq{
		SalesManagerID: "S2", CargoID: "C2", VoyageID: "V1",
		SlotType: domain.SlotRefrigerated, Quantity: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if second.Status != domain.BookingWaitlisted {
		t.Fatalf("second booking should be waitlisted, got %s", second.Status)
	}

	clk.Advance(60 * time.Millisecond)
	released := svc.ReconcileExpired()
	if len(released) != 1 || released[0] != first.ID {
		t.Fatalf("want [%s] released, got %v", first.ID, released)
	}
	promoted, _ := svc.Get(second.ID)
	if promoted.Status != domain.BookingFrozen {
		t.Fatalf("waitlisted booking should be promoted to frozen, got %s", promoted.Status)
	}
	if _, err := svc.Pay(second.ID); err != nil {
		t.Fatalf("promoted booking should be payable: %v", err)
	}

	cancelled, err := svc.Cancel(second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cancelled.Status != domain.BookingCancelled {
		t.Fatalf("cancel returned status %s, want cancelled", cancelled.Status)
	}
	stored, _ := svc.Get(second.ID)
	if stored.Status != domain.BookingCancelled {
		t.Fatalf("stored booking status %s, want cancelled", stored.Status)
	}

	// The slot released by the cancellation must be available to a new customer.
	seed(t, st, func(d *store.Data) {
		d.Cargo["C3"] = &domain.Cargo{ID: "C3", Type: domain.CargoPVModule, TempConfirmed: true}
	})
	third, err := svc.CreateBooking(booking.CreateBookingReq{
		SalesManagerID: "S3", CargoID: "C3", VoyageID: "V1",
		SlotType: domain.SlotRefrigerated, Quantity: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if third.Status != domain.BookingFrozen {
		t.Fatalf("a new booking should take the released slot, got %s", third.Status)
	}
}
