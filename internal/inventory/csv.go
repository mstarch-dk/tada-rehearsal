package inventory

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

var header = []string{"sku", "name", "quantity"}

// ReadCSV reads a stock list with the columns sku, name and quantity.
func ReadCSV(r io.Reader) (*Inventory, error) {
	const byteOrderMark = "\xef\xbb\xbf"

	br := bufio.NewReader(r)
	if prefix, err := br.Peek(len(byteOrderMark)); err == nil && string(prefix) == byteOrderMark {
		if _, err := br.Discard(len(byteOrderMark)); err != nil {
			return nil, fmt.Errorf("discard byte order mark: %w", err)
		}
	}

	cr := csv.NewReader(br)
	cr.FieldsPerRecord = len(header)

	first, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if !slices.Equal(first, header) {
		return nil, fmt.Errorf("header is %q, want %q", first, header)
	}

	var items []Item
	for {
		record, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return New(items)
		}
		if err != nil {
			return nil, fmt.Errorf("read item: %w", err)
		}
		quantity, err := strconv.Atoi(strings.TrimSpace(record[2]))
		if err != nil {
			return nil, fmt.Errorf("item %q: quantity: %w", record[0], err)
		}
		items = append(items, Item{SKU: record[0], Name: record[1], Quantity: quantity})
	}
}
