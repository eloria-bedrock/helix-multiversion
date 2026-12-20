package v1_21_30

import (
	v729 "github.com/eloria-bedrock/helix-multiversion/data/v729"
	"github.com/helix-bedrock/protocol/packet"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v729.BiomeDefinitions()
	io.Bytes(&definitions)
}
