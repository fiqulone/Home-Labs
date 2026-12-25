package httpapi

import (
	"context"
	"testing"
)

func TestDisabledForeignContainer73(t *testing.T) {
	for _, labels := range []map[string]string{
		{"com.docker.compose.project": "asing", "com.docker.compose.service": "app"},
		{"com.docker.compose.project": "homelabs-demo", "com.docker.compose.service": "asing"},
		{},
	} {
		f := setup61c(t, false)
		f.labels = labels
		fake := &fake61c{fixture: f, status: "running"}
		f.m.engine = fake.engine
		if f.m.resume(context.Background(), "demo", "boot73") || len(fake.actions) != 0 {
			t.Fatal(labels, fake.actions)
		}
	}
}
