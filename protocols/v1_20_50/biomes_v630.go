package v1_20_50

import (
	v630 "github.com/eloria-bedrock/helix-multiversion/data/v630"
	"github.com/helix-bedrock/protocol/packet"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v630.BiomeDefinitions()
	io.Bytes(&definitions)
}
