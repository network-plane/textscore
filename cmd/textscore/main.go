package main

import (
	"fmt"
	"strings"

	"github.com/network-plane/textscore"
)

func main() {
	fmt.Println("=== textscore Package Demo ===\n")

	// Example texts using specified European technology companies
	examples := []struct {
		name string
		a    string
		b    string
	}{
		{"Exact match", "ASML", "ASML"},
		{"Case difference", "Spotify", "spotify"},
		{"Punctuation difference", "Nokia Corporation", "Nokia, Corporation"},
		{"Company suffix", "Nokia Corporation", "Nokia"},
		{"Typo", "Ericsson", "Eriksson"},
		{"Different companies", "ASML", "Nokia"},
		{"Similar names", "BOSCH", "Bosch"},
		{"Token order", "OVH Cloud", "Cloud OVH"},
		{"Partial match", "Spotify Technology", "Spotify"},
		{"No match", "Hetzner", "Revolut"},
	}

	// Options for normalization
	opts := textscore.Options{
		Normalize:         true,
		CaseFold:          true,
		StripPunct:        true,
		CollapseSpace:     true,
		DropCompanySuffix: false, // We'll test both
	}

	// Test all metrics
	metrics := []textscore.Metric{
		textscore.MetricLevenshtein,
		textscore.MetricJaccard,
		textscore.MetricDice,
		textscore.MetricHybrid,
	}

	fmt.Println("## Similarity Scores (with normalization)\n")
	fmt.Printf("%-25s | %-15s | %-15s | %-15s | %-15s | %-15s\n",
		"Example", "Levenshtein", "Jaccard", "Dice", "Hybrid", "Distance")
	fmt.Println(strings.Repeat("-", 120))

	for _, ex := range examples {
		fmt.Printf("%-25s | ", ex.name)
		for _, metric := range metrics {
			score := textscore.Similarity(ex.a, ex.b, metric, opts)
			fmt.Printf("%.3f           | ", score)
		}
		dist, within := textscore.Distance(ex.a, ex.b, opts)
		distStr := fmt.Sprintf("%d", dist)
		if !within && opts.MaxDistance > 0 {
			distStr += " (exceeded)"
		}
		fmt.Printf("%-15s\n", distStr)
	}

	fmt.Println("\n" + strings.Repeat("=", 120) + "\n")

	// Test with company suffix removal
	fmt.Println("## Company Suffix Removal Test\n")
	opts.DropCompanySuffix = true
	companyExamples := []struct {
		a string
		b string
	}{
		{"Nokia Corporation", "Nokia"},
		{"Ericsson AB", "Ericsson"},
		{"BOSCH GmbH", "BOSCH"},
		{"ASML Holding NV", "ASML"},
		{"Spotify Technology S.A.", "Spotify"},
		{"OVH SAS", "OVH"},
	}

	fmt.Printf("%-35s | %-30s | %-15s | %-15s\n",
		"String A", "String B", "Without Drop", "With Drop")
	fmt.Println(strings.Repeat("-", 100))

	for _, ex := range companyExamples {
		optsNoDrop := opts
		optsNoDrop.DropCompanySuffix = false
		scoreNoDrop := textscore.Similarity(ex.a, ex.b, textscore.MetricJaccard, optsNoDrop)

		scoreWithDrop := textscore.Similarity(ex.a, ex.b, textscore.MetricJaccard, opts)

		fmt.Printf("%-35s | %-30s | %-15.3f | %-15.3f\n",
			ex.a, ex.b, scoreNoDrop, scoreWithDrop)
	}

	fmt.Println("\n" + strings.Repeat("=", 120) + "\n")

	// Ranking example
	fmt.Println("## Ranking Example: Finding best matches for 'Spotify'\n")
	query := "Spotify"
	candidates := []string{
		"Spotify Technology S.A.",
		"Spotify AB",
		"ASML",
		"Spotify Premium",
		"Nokia",
		"Spotify Music",
		"Ericsson",
		"BOSCH",
		"Hetzner",
		"OVH",
		"N26",
		"Revolut",
	}

	opts.DropCompanySuffix = true
	results := textscore.Rank(query, candidates, textscore.MetricHybrid, opts)

	fmt.Printf("%-5s | %-35s | %-15s\n", "Rank", "Candidate", "Score")
	fmt.Println(strings.Repeat("-", 60))
	for i, result := range results {
		fmt.Printf("%-5d | %-35s | %.3f\n", i+1, result.Value, result.Score)
	}

	fmt.Println("\n" + strings.Repeat("=", 120) + "\n")

	// Test different normalization options
	fmt.Println("## Normalization Options Comparison\n")
	testPair := struct {
		a string
		b string
	}{
		"Ericsson AB",
		"ericsson  ab",
	}

	fmt.Printf("Comparing: '%s' vs '%s'\n\n", testPair.a, testPair.b)
	fmt.Printf("%-20s | %-15s | %-15s | %-15s | %-15s\n",
		"Options", "Levenshtein", "Jaccard", "Dice", "Hybrid")
	fmt.Println(strings.Repeat("-", 85))

	// No normalization
	optsNoNorm := textscore.Options{Normalize: false}
	fmt.Printf("%-20s | ", "No normalization")
	for _, metric := range metrics {
		score := textscore.Similarity(testPair.a, testPair.b, metric, optsNoNorm)
		fmt.Printf("%.3f           | ", score)
	}
	fmt.Println()

	// Case fold only
	optsCase := textscore.Options{Normalize: true, CaseFold: true}
	fmt.Printf("%-20s | ", "Case fold only")
	for _, metric := range metrics {
		score := textscore.Similarity(testPair.a, testPair.b, metric, optsCase)
		fmt.Printf("%.3f           | ", score)
	}
	fmt.Println()

	// Case fold + strip punct
	optsPunct := textscore.Options{Normalize: true, CaseFold: true, StripPunct: true}
	fmt.Printf("%-20s | ", "Case + strip punct")
	for _, metric := range metrics {
		score := textscore.Similarity(testPair.a, testPair.b, metric, optsPunct)
		fmt.Printf("%.3f           | ", score)
	}
	fmt.Println()

	// All normalization
	optsAll := textscore.Options{
		Normalize:     true,
		CaseFold:      true,
		StripPunct:    true,
		CollapseSpace: true,
	}
	fmt.Printf("%-20s | ", "All normalization")
	for _, metric := range metrics {
		score := textscore.Similarity(testPair.a, testPair.b, metric, optsAll)
		fmt.Printf("%.3f           | ", score)
	}
	fmt.Println()

	fmt.Println("\n" + strings.Repeat("=", 120) + "\n")

	// Custom hybrid weights
	fmt.Println("## Custom Hybrid Weights Example\n")
	optsCustom := textscore.Options{
		Normalize: true,
		CaseFold:  true,
		Weights: map[textscore.Metric]float64{
			textscore.MetricJaccard:     0.6,
			textscore.MetricLevenshtein: 0.4,
		},
	}

	testA := "ASML Holding NV"
	testB := "ASML"

	fmt.Printf("Comparing: '%s' vs '%s'\n\n", testA, testB)

	// Default hybrid
	optsDefault := textscore.Options{Normalize: true, CaseFold: true}
	scoreDefault := textscore.Similarity(testA, testB, textscore.MetricHybrid, optsDefault)

	// Custom hybrid
	scoreCustom := textscore.Similarity(testA, testB, textscore.MetricHybrid, optsCustom)

	// Individual metrics
	scoreJaccard := textscore.Similarity(testA, testB, textscore.MetricJaccard, optsDefault)
	scoreDice := textscore.Similarity(testA, testB, textscore.MetricDice, optsDefault)
	scoreLevenshtein := textscore.Similarity(testA, testB, textscore.MetricLevenshtein, optsDefault)

	fmt.Printf("Jaccard:        %.3f\n", scoreJaccard)
	fmt.Printf("Dice:           %.3f\n", scoreDice)
	fmt.Printf("Levenshtein:    %.3f\n", scoreLevenshtein)
	fmt.Printf("Hybrid (default): %.3f\n", scoreDefault)
	fmt.Printf("Hybrid (custom):  %.3f\n", scoreCustom)

	fmt.Println("\n" + strings.Repeat("=", 120) + "\n")

	// Additional ranking example
	fmt.Println("## Ranking Example: Finding best matches for 'Nokia'\n")
	query2 := "Nokia"
	candidates2 := []string{
		"Nokia Corporation",
		"Nokia Networks",
		"Nokia Solutions",
		"ASML",
		"Spotify",
		"Ericsson",
		"BOSCH",
		"Hetzner",
		"OVH",
		"N26",
		"Revolut",
	}

	results2 := textscore.Rank(query2, candidates2, textscore.MetricHybrid, opts)

	fmt.Printf("%-5s | %-35s | %-15s\n", "Rank", "Candidate", "Score")
	fmt.Println(strings.Repeat("-", 60))
	for i, result := range results2 {
		fmt.Printf("%-5d | %-35s | %.3f\n", i+1, result.Value, result.Score)
	}

	fmt.Println("\n=== Demo Complete ===")
}
