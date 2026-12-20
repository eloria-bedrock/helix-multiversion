package v1_18_0

import (
	"github.com/eloria-bedrock/helix-multiversion/data/v475"
	"github.com/eloria-bedrock/helix-multiversion/internal/actors"
	"github.com/helix-bedrock/protocol/packet"
)

var targetActors = actors.MustLoad(v475.EntityIdentifiers())

func targetActorIdentifiers() *packet.AvailableActorIdentifiers {
	return &packet.AvailableActorIdentifiers{SerialisedEntityIdentifiers: targetActors.Raw()}
}
