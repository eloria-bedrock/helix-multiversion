package v1_21_60

import (
	v766 "github.com/eloria-bedrock/helix-multiversion/data/v766"
	"github.com/helix-bedrock/protocol/packet"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v766.BiomeDefinitions()
	io.Bytes(&definitions)
}
