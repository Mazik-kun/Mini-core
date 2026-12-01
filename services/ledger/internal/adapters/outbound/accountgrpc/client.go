package accountgrpc

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	accountv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/account/v1"
	"github.com/Mazik-kun/mini-core/services/ledger/internal/core/domain"
)

type Client struct {
	cli accountv1.AccountServiceClient
}

func New(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("account grpc dial: %w", err)
	}
	return &Client{cli: accountv1.NewAccountServiceClient(conn)}, nil
}

func (c *Client) GetAccount(ctx context.Context, accountID uuid.UUID) (string, string, string, error) {
	resp, err := c.cli.GetAccount(ctx, &accountv1.GetAccountRequest{AccountId: accountID.String()})
	if err != nil {
		return "", "", "", err
	}
	return resp.Currency, resp.Status.String(), resp.CustomerId, nil
}

var _ domain.AccountClient = (*Client)(nil)