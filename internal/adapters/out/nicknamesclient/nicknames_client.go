package nicknamesclient

import (
	"context"

	nicknameentities "badr/internal/modules/nicknames/domain/entities"
)

// NicknamesGetter is the nicknames use case this client calls.
type NicknamesGetter interface {
	Execute(ctx context.Context, count int) ([]nicknameentities.Nickname, error)
}

// Client implements the users module's NicknameProvider by calling the
// nicknames module in-process. Replace it with an HTTP client to extract the module.
type Client struct {
	getRandomNicknames NicknamesGetter
}

func NewClient(getRandomNicknames NicknamesGetter) *Client {
	return &Client{getRandomNicknames: getRandomNicknames}
}

func (c *Client) RandomNicknames(ctx context.Context, count int) ([]string, error) {
	nicknames, err := c.getRandomNicknames.Execute(ctx, count)
	if err != nil {
		return nil, err
	}
	values := make([]string, len(nicknames))
	for i, n := range nicknames {
		values[i] = n.Value
	}
	return values, nil
}
