package templating

import "testing"

func TestRenderString_OK(t *testing.T) {
	vars := map[string]interface{}{
		"uid":   "u1001",
		"token": "abc",
	}

	got, err := RenderString("/users/${uid}?token=${token}", vars)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	want := "/users/u1001?token=abc"
	if got != want {
		t.Fatalf("want=%s got=%s", want, got)
	}
}

func TestRenderString_Unresolved(t *testing.T) {
	vars := map[string]interface{}{
		"uid": "u1001",
	}

	_, err := RenderString("/users/${uid}/${missing}", vars)
	if err == nil {
		t.Fatalf("expect unresolved error, got nil")
	}
}

func TestRenderAny_Nested(t *testing.T) {
	vars := map[string]interface{}{
		"id":   "123",
		"city": "Shanghai",
	}

	in := map[string]interface{}{
		"user": map[string]interface{}{
			"id": "${id}",
		},
		"tags": []interface{}{"A", "${city}"},
		"ok":   true,
	}

	out, err := RenderAny(in, vars)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	m, ok := out.(map[string]interface{})
	if !ok {
		t.Fatalf("out type invalid")
	}

	user := m["user"].(map[string]interface{})
	if user["id"] != "123" {
		t.Fatalf("user.id want 123 got %v", user["id"])
	}

	tags := m["tags"].([]interface{})
	if tags[1] != "Shanghai" {
		t.Fatalf("tags[1] want Shanghai got %v", tags[1])
	}
}
