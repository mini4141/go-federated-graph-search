package platform

import "fmt"

// Product is the demo data shared by the seeders so ids line up in every store.
type Product struct {
	ID          string
	Name        string
	Description string
	Category    string
	Qty         int
	PriceCents  int
}

var (
	adjectives = []string{"Compact", "Rugged", "Silent", "Smart", "Classic", "Portable", "Premium", "Eco"}
	nouns      = []struct{ name, category, desc string }{
		{"Sofa", "furniture", "A comfortable couch for the living room"},
		{"Laptop", "electronics", "A notebook computer for work and study"},
		{"Sneakers", "clothing", "Everyday shoes for running and walking"},
		{"Blender", "kitchen", "A countertop appliance for smoothies and soups"},
		{"Headphones", "electronics", "Over-ear audio with noise reduction"},
		{"Backpack", "outdoor", "A durable bag for hiking and travel"},
		{"Lamp", "furniture", "A desk light with adjustable brightness"},
		{"Kettle", "kitchen", "An electric water boiler for tea and coffee"},
		{"Jacket", "clothing", "A weatherproof coat for cold days"},
		{"Tent", "outdoor", "A shelter for two people on camping trips"},
	}
)

// Catalog builds n deterministic products. Product 1 is always the "Compact Sofa" used by the synonym demo.
func Catalog(n int) []Product {
	out := make([]Product, 0, n)
	for i := 1; i <= n; i++ {
		noun := nouns[(i-1)%len(nouns)]
		adj := adjectives[((i-1)/len(nouns))%len(adjectives)]
		out = append(out, Product{
			ID:          fmt.Sprintf("p%04d", i),
			Name:        fmt.Sprintf("%s %s", adj, noun.name),
			Description: noun.desc,
			Category:    noun.category,
			Qty:         (i * 7) % 50,
			PriceCents:  1999 + (i*137)%90000,
		})
	}
	return out
}
