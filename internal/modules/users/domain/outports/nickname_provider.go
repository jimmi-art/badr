package outports

import "context"

// NicknameProvider is what the users module needs from whoever supplies nicknames.
type NicknameProvider interface {
	// RandomNicknames returns exactly count nicknames.
	RandomNicknames(ctx context.Context, count int) ([]string, error)
}
