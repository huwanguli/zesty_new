package assertx

import (
	"testing"

	"Zest/internal/model"
)

func TestReadValueByKey_ArrayPath(t *testing.T) {
	resp := &model.GenericResponse{
		StatusCode: 200,
		BodyRaw:    []byte(`{}`),
		BodyJSON: map[string]interface{}{
			"items": []interface{}{
				map[string]interface{}{"id": "a1", "name": "A"},
				map[string]interface{}{"id": "b2", "name": "B"},
			},
			"data": map[string]interface{}{
				"users": []interface{}{
					map[string]interface{}{"name": "Tom"},
					map[string]interface{}{"name": "Jerry"},
				},
			},
		},
	}

	v, err := ReadValueByKey("body.items[0].id", resp)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if v != "a1" {
		t.Fatalf("want a1 got %v", v)
	}

	v, err = ReadValueByKey("body.items[1].name", resp)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if v != "B" {
		t.Fatalf("want B got %v", v)
	}

	v, err = ReadValueByKey("body.data.users[1].name", resp)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if v != "Jerry" {
		t.Fatalf("want Jerry got %v", v)
	}
}

func TestReadValueByKey_ArrayPath_NotFound(t *testing.T) {
	resp := &model.GenericResponse{
		StatusCode: 200,
		BodyRaw:    []byte(`{}`),
		BodyJSON: map[string]interface{}{
			"items": []interface{}{
				map[string]interface{}{"id": "a1"},
			},
		},
	}

	if _, err := ReadValueByKey("body.items[2].id", resp); err == nil {
		t.Fatalf("expect out-of-range error")
	}
	if _, err := ReadValueByKey("body.items[0].name", resp); err == nil {
		t.Fatalf("expect missing key error")
	}
	if _, err := ReadValueByKey("body.items[x].id", resp); err == nil {
		t.Fatalf("expect invalid index error")
	}
}
