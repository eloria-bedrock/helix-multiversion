package v1_20_70

import (
	v662 "github.com/eloria-bedrock/helix-multiversion/data/v662"
	"github.com/helix-bedrock/protocol/packet"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v662.BiomeDefinitions()
	io.Bytes(&definitions)
}
