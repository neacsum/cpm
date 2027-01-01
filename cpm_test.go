package main

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestCollectIncludeLinks(t *testing.T) {
	root := filepath.Join("devroot")
	link := func(pkg, mod string) includeLink {
		return includeLink{
			target: filepath.Join(root, pkg, "include", mod),
			name:   mod,
		}
	}

	t.Run("no dependencies", func(t *testing.T) {
		app := &PacUnit{Name: "app"}
		if got := collectIncludeLinks(app, root); len(got) != 0 {
			t.Fatalf("got %v, want empty", got)
		}
	})

	t.Run("transitive chain", func(t *testing.T) {
		libC := &PacUnit{Name: "lib_C"}
		libB := &PacUnit{
			Name:    "lib_B",
			Depends: []DependencyDescriptor{{Name: "lib_C", pack: libC}},
		}
		libA := &PacUnit{
			Name:    "lib_A",
			Depends: []DependencyDescriptor{{Name: "lib_B", pack: libB}},
		}
		app := &PacUnit{
			Name:    "app",
			Depends: []DependencyDescriptor{{Name: "lib_A", pack: libA}},
		}

		want := []includeLink{
			link("lib_A", "lib_A"),
			link("lib_B", "lib_B"),
			link("lib_C", "lib_C"),
		}
		if got := collectIncludeLinks(app, root); !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("diamond dependency deduplicates", func(t *testing.T) {
		libC := &PacUnit{Name: "lib_C"}
		libA := &PacUnit{
			Name:    "lib_A",
			Depends: []DependencyDescriptor{{Name: "lib_C", pack: libC}},
		}
		libB := &PacUnit{
			Name:    "lib_B",
			Depends: []DependencyDescriptor{{Name: "lib_C", pack: libC}},
		}
		app := &PacUnit{
			Name: "app",
			Depends: []DependencyDescriptor{
				{Name: "lib_A", pack: libA},
				{Name: "lib_B", pack: libB},
			},
		}

		want := []includeLink{
			link("lib_A", "lib_A"),
			link("lib_B", "lib_B"),
			link("lib_C", "lib_C"),
		}
		if got := collectIncludeLinks(app, root); !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("multi-module direct and indirect merge", func(t *testing.T) {
		libcom := &PacUnit{Name: "libcom"}
		libA := &PacUnit{
			Name: "lib_A",
			Depends: []DependencyDescriptor{
				{Name: "libcom", Modules: []string{"serial", "bluetooth"}, pack: libcom},
			},
		}
		app := &PacUnit{
			Name: "app",
			Depends: []DependencyDescriptor{
				{Name: "libcom", Modules: []string{"serial"}, pack: libcom},
				{Name: "lib_A", pack: libA},
			},
		}

		want := []includeLink{
			link("libcom", "serial"),
			link("lib_A", "lib_A"),
			link("libcom", "bluetooth"),
		}
		if got := collectIncludeLinks(app, root); !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("extra module of direct dependency via indirect path", func(t *testing.T) {
		libA := &PacUnit{Name: "lib_A"}
		libB := &PacUnit{
			Name: "lib_B",
			Depends: []DependencyDescriptor{
				{Name: "lib_A", Modules: []string{"m2"}, pack: libA},
			},
		}
		app := &PacUnit{
			Name: "app",
			Depends: []DependencyDescriptor{
				{Name: "lib_A", Modules: []string{"m1"}, pack: libA},
				{Name: "lib_B", pack: libB},
			},
		}

		want := []includeLink{
			link("lib_A", "m1"),
			link("lib_B", "lib_B"),
			link("lib_A", "m2"),
		}
		if got := collectIncludeLinks(app, root); !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("cycle terminates without self-link", func(t *testing.T) {
		coolA := &PacUnit{Name: "cool_A"}
		coolB := &PacUnit{Name: "cool_B"}
		coolC := &PacUnit{Name: "cool_C"}
		coolA.Depends = []DependencyDescriptor{{Name: "cool_B", FetchOnly: true, pack: coolB}}
		coolB.Depends = []DependencyDescriptor{
			{Name: "cool_A", FetchOnly: true, pack: coolA},
			{Name: "cool_C", pack: coolC},
		}

		want := []includeLink{
			link("cool_B", "cool_B"),
			link("cool_C", "cool_C"),
		}
		if got := collectIncludeLinks(coolA, root); !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("nil pack pointer is handled safely", func(t *testing.T) {
		app := &PacUnit{
			Name:    "app",
			Depends: []DependencyDescriptor{{Name: "lib_A", pack: nil}},
		}
		want := []includeLink{link("lib_A", "lib_A")}
		if got := collectIncludeLinks(app, root); !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})
}
