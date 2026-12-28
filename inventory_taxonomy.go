package openrtb

import "strconv"

// InventoryTaxonomy is the optional OpenRTB 2.6 inventory/content cattax.
// A nil pointer distinguishes an omitted taxonomy from an explicit unknown ID.
type InventoryTaxonomy int32

// UnmarshalJSON accepts integer IDs, including suppliers' quoted integers.
// A malformed optional signal must not reject an otherwise valid bid request.
// Preserve it as unsupported (0) so it cannot be treated as absent.
func (t *InventoryTaxonomy) UnmarshalJSON(b []byte) error {
	if len(b) >= 2 && b[0] == '"' && b[len(b)-1] == '"' {
		b = b[1 : len(b)-1]
	}
	n, err := strconv.ParseInt(string(b), 10, 32)
	if err != nil {
		n = 0
	}
	*t = InventoryTaxonomy(n)
	return nil
}

// These accessors let codecs support both older and newer OpenRTB models.
func (m *Inventory) InventoryTaxonomyID() *int32     { return (*int32)(m.CategoryTaxonomy) }
func (m *Content) InventoryTaxonomyID() *int32       { return (*int32)(m.CategoryTaxonomy) }
func (m *Inventory) SetInventoryTaxonomyID(id int32) { m.CategoryTaxonomy = (*InventoryTaxonomy)(&id) }
func (m *Content) SetInventoryTaxonomyID(id int32)   { m.CategoryTaxonomy = (*InventoryTaxonomy)(&id) }

// ClearInventoryTaxonomy removes a supplier declaration when replacing category data.
func (m *Inventory) ClearInventoryTaxonomy() { m.CategoryTaxonomy = nil }
