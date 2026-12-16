package transactions

import (
	"regexp"

	"app/apiinput"
	"app/clock"
)

var tanggalPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// ReadInput reads a transaction from a decoded JSON body at p, with the
// checks and messages of Bun's txInputSchema. Unknown keys (such as the
// APK's deleted and created_at) are ignored.
func ReadInput(rd *apiinput.Reader, p apiinput.Path, v any) Input {
	m := rd.Object(p, v)
	field := func(key string) (apiinput.Path, any) { return p.Key(key), apiinput.Field(m, key) }

	var in Input
	in.ID = rd.NonEmptyString(field("id"))
	in.Arah = rd.Enum(p.Key("arah"), apiinput.Field(m, "arah"), "in", "out")
	in.Tanggal = rd.MatchString(p.Key("tanggal"), apiinput.Field(m, "tanggal"), tanggalPattern, "must be YYYY-MM-DD")
	if amount, ok := rd.Int(field("amount")); ok {
		rd.Check(p.Key("amount"), amount >= 0, "amount must be ≥ 0")
		in.Amount = amount
	}
	in.Title = rd.NullableString(field("title"))
	in.KategoriID = rd.NullableString(field("kategori_id"))
	in.Pihak = rd.NullableString(field("pihak"))
	in.Dompet = rd.NullableString(field("dompet"))
	in.Catatan = rd.NullableString(field("catatan"))
	in.Photo = rd.NullableString(field("photo"))
	in.Source = rd.Enum(p.Key("source"), apiinput.Field(m, "source"), "manual", "scan")
	items := rd.Array(field("items"))
	in.Items = make([]Item, 0, len(items))
	for i, v := range items {
		in.Items = append(in.Items, readItem(rd, p.Key("items").Index(i), v))
	}
	in.UpdatedAt = rd.MatchString(p.Key("updated_at"), apiinput.Field(m, "updated_at"), clock.ISOZPattern, "must be ISO UTC (…Z)")

	return in
}

func readItem(rd *apiinput.Reader, p apiinput.Path, v any) Item {
	m := rd.Object(p, v)
	field := func(key string) (apiinput.Path, any) { return p.Key(key), apiinput.Field(m, key) }

	var it Item
	it.Nama = rd.NonEmptyString(field("nama"))
	if qty, ok := rd.Number(field("qty")); ok {
		rd.Check(p.Key("qty"), qty > 0, "qty must be > 0")
		it.Qty = qty
	}
	if price, ok := rd.Int(field("unit_price")); ok {
		rd.Check(p.Key("unit_price"), price >= 0, "Too small: expected number to be >=0")
		it.UnitPrice = price
	}
	it.LineTotal = rd.NullableInt(field("line_total"))

	return it
}
