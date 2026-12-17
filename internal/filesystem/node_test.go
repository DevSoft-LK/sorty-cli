package filesystem

import (
	"testing"
	"time"
)

func TestNewRoot(t *testing.T) {
	local := time.Date(2026, 12, 17, 9, 30, 0, 0, time.FixedZone("Colombo", 19800))
	root := NewRoot(local)
	if err := root.Validate(); err != nil {
		t.Fatal(err)
	}
	if !root.IsRoot() || !root.IsDirectory() || root.IsFile() || root.Name != "/" || root.ParentID != NoParent || root.Size != 0 {
		t.Fatalf("unexpected root %+v", root)
	}
	if root.CreatedAt != local.UTC() || root.ModifiedAt != local.UTC() {
		t.Fatal("expected both timestamps to preserve the instant in UTC")
	}
}

func TestChildNodes(t *testing.T) {
	now := time.Unix(1000, 0).UTC()
	dir := Node{ID: 2, ParentID: RootID, Name: "My Documents", Kind: KindDirectory, CreatedAt: now, ModifiedAt: now}
	if err := dir.Validate(); err != nil {
		t.Fatal(err)
	}
	if dir.IsRoot() || !dir.IsDirectory() || dir.IsFile() {
		t.Fatal("invalid directory classification")
	}
	file := Node{ID: 3, ParentID: dir.ID, Name: "සටහන් 01.PDF", Kind: KindFile, CreatedAt: now, ModifiedAt: now.Add(time.Minute)}
	for _, size := range []int64{0, 42, 1 << 33} {
		file.Size = size
		if err := file.Validate(); err != nil {
			t.Fatal(err)
		}
		if !file.IsFile() || file.IsRoot() || file.IsDirectory() {
			t.Fatal("invalid file classification")
		}
	}
}

func TestInvalidRoot(t *testing.T) {
	for name, change := range map[string]func(*Node){
		"parent": func(n *Node) { n.ParentID = 2 },
		"name":   func(n *Node) { n.Name = "root" },
		"kind":   func(n *Node) { n.Kind = KindFile },
		"size":   func(n *Node) { n.Size = 1 },
	} {
		t.Run(name, func(t *testing.T) {
			root := NewRoot(time.Unix(1000, 0))
			change(&root)
			if root.Validate() == nil {
				t.Fatalf("accepted invalid root %+v", root)
			}
		})
	}
}

func TestInvalidChild(t *testing.T) {
	now := time.Unix(1000, 0).UTC()
	for name, change := range map[string]func(*Node){
		"zero ID":              func(n *Node) { n.ID = 0 },
		"negative ID":          func(n *Node) { n.ID = -1 },
		"missing parent":       func(n *Node) { n.ParentID = NoParent },
		"self parent":          func(n *Node) { n.ParentID = n.ID },
		"unknown kind":         func(n *Node) { n.Kind = "link" },
		"negative size":        func(n *Node) { n.Size = -1 },
		"missing creation":     func(n *Node) { n.CreatedAt = time.Time{} },
		"missing modification": func(n *Node) { n.ModifiedAt = time.Time{} },
		"reversed timestamps":  func(n *Node) { n.ModifiedAt = now.Add(-time.Second) },
		"empty name":           func(n *Node) { n.Name = "" },
		"current":              func(n *Node) { n.Name = "." },
		"parent":               func(n *Node) { n.Name = ".." },
		"nested path":          func(n *Node) { n.Name = "dir/file" },
		"NUL":                  func(n *Node) { n.Name = "a\x00b" },
	} {
		t.Run(name, func(t *testing.T) {
			n := Node{ID: 2, ParentID: RootID, Name: "file.txt", Kind: KindFile, CreatedAt: now, ModifiedAt: now}
			change(&n)
			if n.Validate() == nil {
				t.Fatalf("accepted invalid entry %+v", n)
			}
		})
	}
}
