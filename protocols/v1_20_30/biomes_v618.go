package v1_20_30

import (
	v618 "github.com/eloria-bedrock/helix-multiversion/data/v618"
	"github.com/helix-bedrock/protocol/packet"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v618.BiomeDefinitions()
	io.Bytes(&definitions)
}
