package scan

import "testing"

func TestParseFields(t *testing.T) {
	fm := "name: demo\n" +
		"description: >\n" +
		"  Baris pertama\n" +
		"  baris kedua.\n" +
		"\n" +
		"license: MIT\n" +
		"quoted: \"a: \\\"b\\\"\"\n" +
		"single: 'it''s'\n" +
		"literal: |\n" +
		"  satu\n" +
		"  dua\n" +
		"plain: awal\n" +
		"  lanjutan\n" +
		"empty:"
	fields := ParseFields(fm)
	want := []Field{
		{Key: "name", Value: "demo", Start: 0, End: 1},
		{Key: "description", Value: "Baris pertama baris kedua.", Start: 1, End: 4},
		{Key: "license", Value: "MIT", Start: 5, End: 6},
		{Key: "quoted", Value: `a: "b"`, Start: 6, End: 7},
		{Key: "single", Value: "it's", Start: 7, End: 8},
		{Key: "literal", Value: "satu\ndua", Start: 8, End: 11},
		{Key: "plain", Value: "awal lanjutan", Start: 11, End: 13},
		{Key: "empty", Value: "", Start: 13, End: 14},
	}
	if len(fields) != len(want) {
		t.Fatalf("dapat %d field: %+v", len(fields), fields)
	}
	for i := range want {
		if fields[i] != want[i] {
			t.Errorf("field %d = %+v, ingin %+v", i, fields[i], want[i])
		}
	}
	if v, ok := FieldValue(fm, "Description"); !ok || v != "Baris pertama baris kedua." {
		t.Fatalf("FieldValue = %q, %v", v, ok)
	}
	if _, ok := FieldValue(fm, "tidak-ada"); ok {
		t.Fatal("kunci yang tidak ada harus false")
	}
}

func TestParseFieldsIgnoresNestedKeys(t *testing.T) {
	fields := ParseFields("metadata:\n  name: bukan-nama\ndescription: x")
	if len(fields) != 2 || fields[0].Key != "metadata" || fields[1].Key != "description" {
		t.Fatalf("field = %+v", fields)
	}
	if _, ok := FieldValue("metadata:\n  name: bukan-nama", "name"); ok {
		t.Fatal("kunci bersarang tidak boleh dianggap name")
	}
}
