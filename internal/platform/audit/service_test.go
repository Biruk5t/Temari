package audit

import "testing"

// Only validate() is unit-testable without a database - Log/LogStandalone
// need a real Postgres connection (RLS, set_config, etc.), same limitation
// noted throughout internal/platform/identity: repository/service DB calls
// are exercised by scripts/test_rls_isolation.sh and manual verification,
// not Go unit tests, in this sandbox (no Docker/Postgres available here).

func TestValidate_MissingSchoolID(t *testing.T) {
	err := validate(Entry{Action: "auth.login.success"})
	if err != ErrMissingSchoolID {
		t.Errorf("err = %v, want %v", err, ErrMissingSchoolID)
	}
}

func TestValidate_MissingAction(t *testing.T) {
	err := validate(Entry{SchoolID: "school-1"})
	if err != ErrMissingAction {
		t.Errorf("err = %v, want %v", err, ErrMissingAction)
	}
}

func TestValidate_OK(t *testing.T) {
	err := validate(Entry{SchoolID: "school-1", Action: "auth.login.success"})
	if err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

func TestMarshalNullable_Nil(t *testing.T) {
	got, err := marshalNullable(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("marshalNullable(nil) = %v, want nil", got)
	}
}

func TestMarshalNullable_Value(t *testing.T) {
	got, err := marshalNullable(map[string]string{"status": "active"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, ok := got.(string)
	if !ok {
		t.Fatalf("marshalNullable(...) returned %T, want string", got)
	}
	if s != `{"status":"active"}` {
		t.Errorf("marshalNullable(...) = %s, want {\"status\":\"active\"}", s)
	}
}
