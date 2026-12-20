package v1_20_80

import (
	v671 "github.com/eloria-bedrock/helix-multiversion/data/v671"
	"github.com/helix-bedrock/protocol/packet"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v671.BiomeDefinitions()
	io.Bytes(&definitions)
}
