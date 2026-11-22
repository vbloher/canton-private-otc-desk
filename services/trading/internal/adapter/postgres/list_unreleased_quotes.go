package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/vbloher/canton-private-otc-desk/pkg/otel/tracer"
	"github.com/vbloher/canton-private-otc-desk/services/trading/internal/domain"
)

func (p *Postgres) ListUnreleasedQuotes(ctx context.Context, validAfter time.Time) ([]domain.Quote, error) {
	ctx, span := tracer.Start(ctx, "adapter postgres ListUnreleasedQuotes")
	defer span.End()

	const sql = `SELECT ` + quoteColumns + ` FROM quotes
                 WHERE released_at IS NULL AND status IN ('expired', 'cancelled', 'lost', 'failed')
                   AND valid_until > $1
                 ORDER BY valid_until, id`

	txOrPool := p.tx.TryExtractTX(ctx)

	rows, err := txOrPool.Query(ctx, sql, validAfter)
	if err != nil {
		return nil, fmt.Errorf("txOrPool.Query: %w", err)
	}

	quotes, err := collectQuotes(rows)
	if err != nil {
		return nil, fmt.Errorf("collectQuotes: %w", err)
	}

	return quotes, nil
}
