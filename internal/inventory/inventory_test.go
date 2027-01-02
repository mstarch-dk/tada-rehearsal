package inventory

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func newInventory(t *testing.T) *Inventory {
	t.Helper()
	inv, err := New([]Item{
		{SKU: "W-400", Name: "Washer M8", Quantity: 50},
		{SKU: "N-100", Name: "Nut M8", Quantity: 0},
		{SKU: "B-200", Name: "Bolt M8", Quantity: 3},
	})
	if err != nil {
		t.Fatal(err)
	}
	return inv
}

func TestNewRejectsDuplicateSKU(t *testing.T) {
	if _, err := New([]Item{{SKU: "A"}, {SKU: "A"}}); err == nil {
		t.Error("New() accepted a duplicate SKU")
	}
}

func TestRemove(t *testing.T) {
	inv := newInventory(t)
	if err := inv.Remove("B-200", 2); err != nil {
		t.Fatal(err)
	}
	if got := inv.Quantity("B-200"); got != 1 {
		t.Errorf("quantity = %d, want 1", got)
	}
}

func TestRemoveMoreThanInStock(t *testing.T) {
	inv := newInventory(t)
	if err := inv.Remove("B-200", 4); !errors.Is(err, ErrInsufficientStock) {
		t.Errorf("Remove() = %v, want %v", err, ErrInsufficientStock)
	}
	if got := inv.Quantity("B-200"); got != 3 {
		t.Errorf("quantity = %d, want 3", got)
	}
}

func TestLowIsOrderedBySKU(t *testing.T) {
	var got []string
	for _, item := range newInventory(t).Low(10) {
		got = append(got, item.SKU)
	}
	if want := []string{"B-200", "N-100"}; !slices.Equal(got, want) {
		t.Errorf("Low(10) = %v, want %v", got, want)
	}
}

func TestReadCSV(t *testing.T) {
	inv, err := ReadCSV(strings.NewReader("sku,name,quantity\nB-200,Bolt M8,3\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := inv.Quantity("B-200"); got != 3 {
		t.Errorf("quantity = %d, want 3", got)
	}
}

func TestReadCSVQuantitySpaces(t *testing.T) {
	valid := []struct {
		name   string
		record string
		want   Item
	}{
		{name: "leading space", record: "A-1,Bolt, 3\n", want: Item{SKU: "A-1", Name: "Bolt", Quantity: 3}},
		{name: "trailing space", record: "A-1,Bolt,3 \n", want: Item{SKU: "A-1", Name: "Bolt", Quantity: 3}},
		{name: "spaces on both sides", record: "A-1,Bolt, 3 \n", want: Item{SKU: "A-1", Name: "Bolt", Quantity: 3}},
		{name: "SKU and name unchanged", record: " A-1 , Bolt , 3 \n", want: Item{SKU: " A-1 ", Name: " Bolt ", Quantity: 3}},
	}
	for _, tt := range valid {
		t.Run(tt.name, func(t *testing.T) {
			inv, err := ReadCSV(strings.NewReader("sku,name,quantity\n" + tt.record))
			if err != nil {
				t.Fatal(err)
			}
			got, ok := inv.items[tt.want.SKU]
			if !ok {
				t.Fatalf("ReadCSV() did not preserve SKU %q", tt.want.SKU)
			}
			if got != tt.want {
				t.Errorf("ReadCSV() item = %#v, want %#v", got, tt.want)
			}
		})
	}

	invalid := []struct {
		name     string
		quantity string
	}{
		{name: "not a number", quantity: "3 pieces"},
		{name: "empty", quantity: ""},
		{name: "spaces only", quantity: "   "},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			input := "sku,name,quantity\nA-1,Bolt," + tt.quantity + "\n"
			if _, err := ReadCSV(strings.NewReader(input)); err == nil {
				t.Errorf("ReadCSV() accepted quantity %q", tt.quantity)
			}
		})
	}
}

func TestReadCSVRejectsWrongHeader(t *testing.T) {
	if _, err := ReadCSV(strings.NewReader("name,sku,quantity\n")); err == nil {
		t.Error("ReadCSV() accepted a wrong header")
	}
}

func TestReadCSVWithByteOrderMark(t *testing.T) {
	const list = "sku,name,quantity\nB-200,Bolt M8,3\nN-100,Nut M8,0\n"
	want, err := ReadCSV(strings.NewReader(list))
	if err != nil {
		t.Fatal(err)
	}
	got, err := ReadCSV(strings.NewReader("\ufeff" + list))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadCSV() with byte order mark = %#v, want %#v", got, want)
	}
}

func TestReadCSVWithByteOrderMarkRejectsWrongHeader(t *testing.T) {
	if _, err := ReadCSV(strings.NewReader("\ufeffname,sku,quantity\n")); err == nil {
		t.Error("ReadCSV() accepted a wrong header after a byte order mark")
	}
}

func TestReadCSVByteOrderMarkElsewhere(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "quoted first header field", input: "\"\ufeffsku\",name,quantity\n"},
		{name: "later header field", input: "sku,\ufeffname,quantity\n"},
		{name: "repeated leading byte order mark", input: "\ufeff\ufeffsku,name,quantity\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ReadCSV(strings.NewReader(tt.input)); err == nil {
				t.Error("ReadCSV() accepted a byte order mark outside the input prefix")
			}
		})
	}

	t.Run("item data", func(t *testing.T) {
		inv, err := ReadCSV(strings.NewReader("sku,name,quantity\n\ufeffB-200,Bolt \ufeffM8,3\n"))
		if err != nil {
			t.Fatal(err)
		}
		item, ok := inv.items["\ufeffB-200"]
		if !ok {
			t.Fatal("ReadCSV() did not preserve the byte order mark in the SKU")
		}
		if item.Name != "Bolt \ufeffM8" {
			t.Errorf("item name = %q, want %q", item.Name, "Bolt \ufeffM8")
		}
	})
}
