package v1_16_100

import (
	"github.com/eloria-bedrock/helix-multiversion/data/v419"
	"github.com/eloria-bedrock/helix-multiversion/internal/actors"
	"github.com/helix-bedrock/protocol/packet"
)

var targetActors = actors.MustLoad(v419.EntityIdentifiers())

func targetActorIdentifiers() *packet.AvailableActorIdentifiers {
	return &packet.AvailableActorIdentifiers{SerialisedEntityIdentifiers: targetActors.Raw()}
}
