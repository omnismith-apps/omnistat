package manifest_test

import (
	"reflect"
	"testing"

	"github.com/omnismith-apps/go-kit/schema"

	"github.com/omnismith-apps/omnistat/internal/manifest"
)

// The kinds are the kinds of the shared schema reconciler, so that a
// manifest.Kind passes to it without a conversion.
func TestKinds_AreTheReconcilerKinds(t *testing.T) {
	if reflect.TypeFor[manifest.Kind]() != reflect.TypeFor[schema.Kind]() {
		t.Fatal("manifest.Kind must be schema.Kind")
	}
	pairs := map[manifest.Kind]schema.Kind{
		manifest.KindText: schema.KindText, manifest.KindNumber: schema.KindNumber, manifest.KindBoolean: schema.KindBoolean,
		manifest.KindDate: schema.KindDate, manifest.KindDatetime: schema.KindDatetime, manifest.KindList: schema.KindList,
		manifest.KindMetric: schema.KindMetric, manifest.KindReference: schema.KindReference,
	}
	for m, s := range pairs {
		if m != s {
			t.Errorf("kind %q differs from %q", m, s)
		}
		if !m.Valid() {
			t.Errorf("kind %q must be valid", m)
		}
	}
	if !reflect.DeepEqual(manifest.Kinds(), schema.Kinds()) {
		t.Fatalf("Kinds() = %v, want %v", manifest.Kinds(), schema.Kinds())
	}
	if manifest.Kind("file").Valid() {
		t.Fatal("a file attribute is not a valid kind")
	}
}

// Schema copies what the reconciler reads and sets Component from Module.
func TestDesired_Schema(t *testing.T) {
	d := manifest.Desired{
		Host: "host",
		Templates: []manifest.DesiredTemplate{
			{Slug: "host", Name: "Host", Description: "A machine"},
			{Slug: "gadget", Name: "Gadget", Entity: true, Module: "gadget", Key: "gadget"},
		},
		Attributes: []manifest.DesiredAttribute{
			{Slug: "cpu_arch", Name: "Arch", Description: "d", Kind: manifest.KindList, Options: []string{"amd64", "arm64"},
				Templates: []string{"host"}, Module: "cpu", Key: "arch", Platforms: []string{"linux"}},
			{Slug: "gadget_host", Name: "Managed by", Kind: manifest.KindReference, Templates: []string{"gadget"},
				Module: "gadget", Key: "host", EntityTemplate: "gadget", Target: "host", Display: "cpu_model"},
		},
	}
	want := schema.Desired{
		Templates: []schema.DesiredTemplate{
			{Slug: "host", Name: "Host", Description: "A machine"},
			{Slug: "gadget", Name: "Gadget"},
		},
		Attributes: []schema.DesiredAttribute{
			{Slug: "cpu_arch", Name: "Arch", Description: "d", Kind: schema.KindList, Options: []string{"amd64", "arm64"},
				Templates: []string{"host"}, Component: "cpu"},
			{Slug: "gadget_host", Name: "Managed by", Kind: schema.KindReference, Templates: []string{"gadget"},
				Target: "host", Display: "cpu_model", Component: "gadget"},
		},
	}
	if got := d.Schema(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Schema():\n got %+v\nwant %+v", got, want)
	}
}

func TestDesired_Schema_Empty(t *testing.T) {
	got := manifest.Desired{}.Schema()
	if len(got.Templates) != 0 || len(got.Attributes) != 0 {
		t.Fatalf("empty Desired: %+v", got)
	}
}
