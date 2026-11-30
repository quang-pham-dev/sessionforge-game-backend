package clients

import (
	"context"

	"sessionforge/internal/go/identity"
)

type IdentityProvider struct {
	client *IdentityClient
}

func NewIdentityProvider(client *IdentityClient) *IdentityProvider {
	return &IdentityProvider{client: client}
}

func (p *IdentityProvider) Register(ctx context.Context, email, password string) (identity.Identity, error) {
	response, err := p.client.Register(ctx, "gateway-register", "", email, password)
	if err != nil {
		return identity.Identity{}, err
	}
	return identity.Identity{
		ID:    response.GetIdentity().GetPlayerId(),
		Email: response.GetIdentity().GetUsername(),
		Role:  response.GetIdentity().GetRole(),
	}, nil
}

func (p *IdentityProvider) Login(ctx context.Context, email, password string) (identity.Identity, error) {
	response, err := p.client.Login(ctx, "gateway-login", email, password)
	if err != nil {
		return identity.Identity{}, err
	}
	return identity.Identity{
		ID:    response.GetIdentity().GetPlayerId(),
		Email: response.GetIdentity().GetUsername(),
		Role:  response.GetIdentity().GetRole(),
	}, nil
}
