package v1_20_0

import (
	v589 "github.com/eloria-bedrock/helix-multiversion/data/v589"
	"github.com/helix-bedrock/protocol/packet"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v589.BiomeDefinitions()
	io.Bytes(&definitions)
}
