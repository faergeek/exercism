package nucleotidecount

import "fmt"

// Histogram is a mapping from nucleotide to its count in given DNA.
type Histogram map[byte]int

// DNA is a list of nucleotides.
type DNA string

// Counts generates a histogram of valid nucleotides in the given DNA.
// Returns an error if d contains an invalid nucleotide.
func (d DNA) Counts() (Histogram, error) {
	h := Histogram{'A': 0, 'C': 0, 'G': 0, 'T': 0}

	for i := 0; i < len(d); i++ {
		b := d[i]
		switch b {
		case 'A', 'C', 'G', 'T':
			h[b]++
		default:
			return nil, fmt.Errorf("invalid nucleotide: %q", b)
		}
	}

	return h, nil
}
