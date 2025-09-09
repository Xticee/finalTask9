package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var tests = []struct {
	slice []int
	max   int
}{
	{
		slice: []int{45, 67, 23, 89, 12, 78, 34, 56, 91, 28, 73, 41, 85, 19, 62, 37,
			94, 26, 58, 83, 15, 69, 42, 97, 31, 76, 54, 88, 22, 64, 39, 92, 17, 71,
			48, 86, 29, 63, 44, 79, 33, 95, 18, 52, 87, 24, 75, 46, 93, 27, 68, 35,
			81, 59, 96, 21, 74, 47, 84, 38, 72, 25, 90, 55},
		max: 97,
	},
	{
		slice: []int{-45, -67, -23, -89, -12, -78, -34, -56, -91, -28, -73, -41, -85,
			-19, -62, -37, -94, -26, -58, -83, -15, -69, -42, -97, -31, -76, -54, -88,
			-22, -64, -39, -92, -17, -71, -48, -86, -29, -63, -44, -79, -33, -95, -18,
			-52, -87, -24, -75, -46, -93, -27, -68, -35, -81, -59, -96, -21, -74, -47,
			-84, -38, -72, -25, -90, -55},
		max: -12,
	},
	{
		slice: []int{45, -67, 23, -89, 12, -78, 34, -56, 91, -28, 73, -41, 85, -19, 62,
			-37, 94, -26, 58, -83, 15, -69, 42, -97, 31, -76, 54, -88, 22, -64, 39, -92,
			17, 71, 48, 86, 29, 63, 44, 79, 33, 95, 18, 52, 87, 24, 75, 46, 93, 27, 68,
			35, 81, 59, 96, 21, 74, 47, 84, 38, 72, 25, 90, 55},
		max: 96,
	},
}

func TestGenerateRandomElements(t *testing.T) {
	require.Nil(t, generateRandomElements(0))

	sizeSlice := []int{1, 5, 134}
	for _, expected := range sizeSlice {
		actual := len(generateRandomElements(expected))
		require.Equal(t, expected, actual)
	}
}

func TestMaximum(t *testing.T) {
	for _, obj := range tests {
		actualMax := maximum(obj.slice)
		assert.Equal(t, obj.max, actualMax)
	}
}

func TestMaxChunks(t *testing.T) {
	for _, obj := range tests {
		actualMax := maxChunks(obj.slice)
		assert.Equal(t, obj.max, actualMax)
	}
}
