package repo

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStockMovementRepository_Delete(t *testing.T) {
	ctx := context.Background()
	item := useEntities(t, 1)[0]
	gid := tGroup.ID

	add := func(kind string, qty float64) StockMovement {
		m, err := tRepos.StockMovements.Create(ctx, gid, item.ID, "tester", StockMovementCreate{Type: kind, Quantity: qty})
		require.NoError(t, err)
		return m
	}
	quantity := func() float64 {
		q, err := tRepos.StockMovements.Quantity(ctx, gid, item.ID)
		require.NoError(t, err)
		return q
	}
	find := func(id uuid.UUID) StockMovement {
		all, err := tRepos.StockMovements.List(ctx, gid, item.ID)
		require.NoError(t, err)
		for _, m := range all {
			if m.ID == id {
				return m
			}
		}
		t.Fatalf("movement %s not found", id)
		return StockMovement{}
	}

	add(StockMovementAdjustment, 10)
	first := add(StockMovementOut, 3) // 7
	second := add(StockMovementIn, 5) // 12

	// reverting an entry shifts the later totals and the entity quantity
	require.NoError(t, tRepos.StockMovements.Delete(ctx, gid, item.ID, first.ID))
	assert.InDelta(t, 15.0, quantity(), 1e-9)
	assert.InDelta(t, 15.0, *find(second.ID).QuantityAfter, 1e-9)

	// a later adjustment absorbs the change
	adj := add(StockMovementAdjustment, 4)
	require.NoError(t, tRepos.StockMovements.Delete(ctx, gid, item.ID, second.ID))
	assert.InDelta(t, 4.0, quantity(), 1e-9)
	assert.InDelta(t, -6.0, find(adj.ID).Quantity, 1e-9)

	// the result can't be negative
	in := add(StockMovementIn, 5) // 9
	add(StockMovementOut, 8)      // 1
	err := tRepos.StockMovements.Delete(ctx, gid, item.ID, in.ID)
	require.ErrorIs(t, err, ErrInvalidStockMovement)
	assert.InDelta(t, 1.0, quantity(), 1e-9)

	// other groups can't delete
	require.Error(t, tRepos.StockMovements.Delete(ctx, uuid.New(), item.ID, in.ID))
}
