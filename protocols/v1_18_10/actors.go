package v1_18_10

import (
	"github.com/eloria-bedrock/helix-multiversion/data/v486"
	"github.com/eloria-bedrock/helix-multiversion/internal/actors"
	"github.com/helix-bedrock/protocol/packet"
)

var targetActors = actors.MustLoad(v486.EntityIdentifiers())

func targetActorIdentifiers() *packet.AvailableActorIdentifiers {
	return &packet.AvailableActorIdentifiers{SerialisedEntityIdentifiers: targetActors.Raw()}
}
