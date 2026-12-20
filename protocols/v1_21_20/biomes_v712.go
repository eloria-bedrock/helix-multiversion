package v1_21_20

import (
	v712 "github.com/eloria-bedrock/helix-multiversion/data/v712"
	"github.com/helix-bedrock/protocol/packet"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v712.BiomeDefinitions()
	io.Bytes(&definitions)
}
