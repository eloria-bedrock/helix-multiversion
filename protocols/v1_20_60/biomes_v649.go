package v1_20_60

import (
	v649 "github.com/eloria-bedrock/helix-multiversion/data/v649"
	"github.com/helix-bedrock/protocol/packet"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v649.BiomeDefinitions()
	io.Bytes(&definitions)
}
