package v1_21_0

import (
	v685 "github.com/eloria-bedrock/helix-multiversion/data/v685"
	"github.com/helix-bedrock/protocol/packet"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v685.BiomeDefinitions()
	io.Bytes(&definitions)
}
