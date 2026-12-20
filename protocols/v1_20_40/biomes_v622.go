package v1_20_40

import (
	v622 "github.com/eloria-bedrock/helix-multiversion/data/v622"
	"github.com/helix-bedrock/protocol/packet"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v622.BiomeDefinitions()
	io.Bytes(&definitions)
}
