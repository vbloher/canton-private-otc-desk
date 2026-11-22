package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/vbloher/canton-private-otc-desk/pkg/otel/tracer"
	"github.com/vbloher/canton-private-otc-desk/services/trading/internal/domain"
)

func (p *Postgres) MarkQuoteReleased(ctx context.Context, id uuid.UUID, at time.Time) error {
	ctx, span := tracer.Start(ctx, "adapter postgres MarkQuoteReleased")
	defer span.End()

	const sql = `UPDATE quotes SET released_at = COALESCE(released_at, $2) WHERE id = $1`

	txOrPool := p.tx.TryExtractTX(ctx)

	tag, err := txOrPool.Exec(ctx, sql, id, at)
	if err != nil {
		return fmt.Errorf("txOrPool.Exec: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}
