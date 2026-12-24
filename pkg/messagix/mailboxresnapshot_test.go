package messagix

import (
	"slices"
	"testing"

	"go.mau.fi/mautrix-meta/pkg/messagix/table"
)

func TestMailboxResnapshotAdvancedReceipts(t *testing.T) {
	receipt := func(thread, contact, watermark int64) *table.LSUpdateReadReceipt {
		return &table.LSUpdateReadReceipt{ThreadKey: thread, ContactId: contact, ReadWatermarkTimestampMs: watermark}
	}
	expect := func(name string, got []*table.LSUpdateReadReceipt, want ...*table.LSUpdateReadReceipt) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %d receipts, want %d", name, len(got), len(want))
		}
	}

	var st mailboxResnapshotState
	first := []*table.LSUpdateReadReceipt{receipt(1, 10, 100), receipt(1, 11, 0), receipt(2, 10, 50)}
	expect("unseeded", st.advancedReceipts(first, nil), first[0], first[2])
	st.updateReceipts(first)
	expect("same snapshot", st.advancedReceipts(first, nil))

	second := []*table.LSUpdateReadReceipt{receipt(1, 10, 100), receipt(1, 11, 200), receipt(2, 10, 40), receipt(3, 12, 70)}
	expect("advanced", st.advancedReceipts(second, nil), second[1], second[3])
	expect("changed thread skipped", st.advancedReceipts(second, map[int64]int64{1: 300}), second[3])
	st.updateReceipts(second)
	expect("committed", st.advancedReceipts(second, nil))
	if got := st.lastReceipts[readReceiptKey{2, 10}]; got != 50 {
		t.Errorf("watermark moved backwards to %d", got)
	}
}
