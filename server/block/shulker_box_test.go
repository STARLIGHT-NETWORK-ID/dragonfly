package block_test

import (
	"testing"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/entity"
	"github.com/df-mc/dragonfly/server/world"
)

func TestShulkerBoxZeroValueModelDoesNotPanic(t *testing.T) {
	var sb block.ShulkerBox
	m := sb.Model()
	boxes := m.BBox(cube.Pos{}, nil)
	if len(boxes) == 0 {
		t.Fatal("expected non-empty BBox for zero-value ShulkerBox")
	}
}

func TestAllRegisteredBlockModelsDoNotPanic(t *testing.T) {
	w := world.Config{Synchronous: true, Entities: entity.DefaultRegistry}.New()
	defer w.Close()

	blocks := world.Blocks()
	if len(blocks) == 0 {
		t.Fatal("expected registered blocks in DefaultBlockRegistry")
	}
	for i, b := range blocks {
		if b.Model() == nil {
			t.Fatalf("nil Model for block index %d (%T)", i, b)
		}
	}
}
