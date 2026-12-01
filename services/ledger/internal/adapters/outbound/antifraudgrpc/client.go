package antifraudgrpc

import (
    "context"
    "fmt"

    "github.com/google/uuid"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"

    afv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/antifraud/v1"
    commonv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/common/v1"
    "github.com/Mazik-kun/mini-core/services/ledger/internal/core/domain"
)

type Client struct{ cli afv1.AntifraudServiceClient }

func New(addr string) (*Client, error) {
    conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil { return nil, fmt.Errorf("antifraud grpc dial: %w", err) }
    return &Client{cli: afv1.NewAntifraudServiceClient(conn)}, nil
}

func (c *Client) CheckTransfer(ctx context.Context, from, to uuid.UUID, amount int64, currency string) (string, []string, error) {
    resp, err := c.cli.CheckTransfer(ctx, &afv1.CheckTransferRequest{
        FromAccountId: from.String(),
        ToAccountId:   to.String(),
        Amount:        &commonv1.Money{Amount: amount, Currency: currency},
    })
    if err != nil { return "", nil, err }

    verdict := "ALLOW"
    if resp.Verdict == afv1.Verdict_VERDICT_DENY { verdict = "DENY" }
    return verdict, resp.Reasons, nil
}

var _ domain.AntifraudClient = (*Client)(nil)