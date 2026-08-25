package content

import "strings"

type Brief struct {
	Hook string
	Body string
	CTA  string
}

func BuildBrief(shopDesc, demonstrate, skuName string) Brief {
	skuName = strings.TrimSpace(skuName)
	if skuName == "" {
		skuName = "a peça"
	}
	shopDesc = strings.TrimSpace(shopDesc)
	if shopDesc == "" {
		shopDesc = "uma loja pequena, com poucas peças e muito critério"
	}
	demonstrate = strings.TrimSpace(demonstrate)
	if demonstrate == "" {
		demonstrate = "o caimento, o tecido e por que essa peça vale a margem"
	}
	return Brief{
		Hook: skuName + ": para de brigar por preço e olha o produto.",
		Body: shopDesc + ". Hoje o ponto é " + demonstrate + ".",
		CTA:  "Comenta QUERO que eu te mando o link.",
	}
}
