package antifraudgrpc

import (
	"google.golang.org/grpc"

	antifraudv1 "github.com/Mazik-kun/mini-core/contracts/gen/bank/antifraud/v1"
	"github.com/Mazik-kun/mini-core/services/api-gateway/internal/outbound/grpcconn"
)

// Client встраивает сгенерированный клиент, поэтому удовлетворяет любому
// интерфейсу port.AntifraudClient, который берёт подмножество его методов.
type Client struct {
	antifraudv1.AntifraudServiceClient
	conn *grpc.ClientConn
}

// New создаёт соединение через grpcconn.Dial - как у остальных клиентов шлюза.
// Именно там подключены interceptors, которые пробрасывают authorization и request_id.
func New(o grpcconn.Options) (*Client, error) {
	o.Name = "antifraud"
	conn, err := grpcconn.Dial(o)
	if err != nil {
		return nil, err
	}
	return &Client{AntifraudServiceClient: antifraudv1.NewAntifraudServiceClient(conn), conn: conn}, nil
}

func (c *Client) Conn() *grpc.ClientConn { return c.conn }
func (c *Client) Close() error           { return c.conn.Close() }