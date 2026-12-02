package router

import "testing"

func TestRaisedDefaultPolicyAndBounds(t *testing.T) {
	p := DefaultPolicy()
	if p.File != 104857600 || p.Batch != 524288000 || p.Files != 20 {
		t.Fatal(p)
	}
	for _, key := range []string{"MAX_FILE_BYTES", "MAX_BATCH_BYTES", "MAX_FILES"} {
		t.Setenv(key, "")
	}
	got, e := PolicyFromEnv()
	if e != nil || got != p {
		t.Fatal(got, e)
	}
	for _, tc := range []struct{ key, value string }{{"MAX_FILE_BYTES", "104857601"}, {"MAX_BATCH_BYTES", "524288001"}, {"MAX_FILES", "21"}, {"MAX_FILE_BYTES", "0"}, {"MAX_BATCH_BYTES", "1"}} {
		t.Run(tc.key+tc.value, func(t *testing.T) {
			t.Setenv(tc.key, tc.value)
			if _, e := PolicyFromEnv(); e == nil {
				t.Fatal("invalid limit accepted")
			}
		})
	}
}
