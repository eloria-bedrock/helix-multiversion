package v1_20_10

import (
	v594 "github.com/eloria-bedrock/helix-multiversion/data/v594"
	"github.com/helix-bedrock/protocol/packet"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v594.BiomeDefinitions()
	io.Bytes(&definitions)
}
