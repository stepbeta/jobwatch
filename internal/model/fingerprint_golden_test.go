package model

import "testing"

// TestFingerprintGolden guards offer identity across the shared location
// splitter. The hashes were recorded from the pre-refactor LocationBucket
// output and MUST NOT change: a change here would silently alter
// deduplication for existing offers.
func TestFingerprintGolden(t *testing.T) {
	for _, tt := range []struct {
		location, bucket, want string
	}{
		{"Paris, France", "paris", "b9c7dd1e0d41056f5f0cd5d749f969556ca30ca7d8641d3dc2f0e1ada5dc6be1"},
		{"Berlin, Germany", "berlin", "12b4ec0e39f4bd472154d7582c858580c9171d1dcdafc8ce0333ef126af8517c"},
		{"Remote - Europe", "remote europe", "1f2b67b675a70133c2bbd5b1bd5656af92586e0de7e7b1cfa2d405c3c1231099"},
		{"Remote, United States", "remote united states", "1ac7477600a8a884913b6b3b6d93ff28ec33948856f40748845ee85ffb651e70"},
		{"London, UK", "london", "600739631318ed972350cdc3acd3ac61633ee215ad84037ff39a570c9a154e70"},
		{"Amsterdam, Netherlands; Berlin, Germany", "amsterdam", "d5682dca7cda5058d3a3aa12f4e70747aeedd788df9e53af9d6933b372fc1c2a"},
		{"France (Remote)", "france", "ba81486b7fcbcb8588c6b7b7fa1e717f4c6f74f7c15df5a09079a6a785101d6e"},
		{"New York, NY", "new york", "ca7ba97c7fa3a0e33d7b56857cc68d99fc4c7a57ceb8b27898cfb34a111a7afc"},
		{"Aix-en-Provence", "aix en provence", "ba9fb8084eb29e0baf9a853907509ebc4d66ce1292ab668a99afcc578dcd8cf3"},
		{"Europe · France", "europe france", "85b7fd35b46ca70902fa7fb29fa4e2aff3ddbeeef0cdf59b79c70962995c091c"},
		{"Sophia Antipolis, France", "sophia antipolis", "5931cb31304a20f96dd3f3e5b1d6ee254b01646a1d6209e21e16b46b2f5acf35"},
		{"anywhere in the world", "anywhere in the world", "df054341d79e75f15115ea61bde1832b228d9d2b6c9e73feca90d7b8d557e2f7"},
		{"", "", "ddb04eafa51452c2ed9edfddebcd16bba4611b7189092e48637ef9fad6388cf2"},
		{"Paris, Île-de-France, France", "paris", "b9c7dd1e0d41056f5f0cd5d749f969556ca30ca7d8641d3dc2f0e1ada5dc6be1"},
		{"Hybrid - Lyon", "hybrid lyon", "6bcb5e594d1864c8f3d46b640fbcdfa62714e2dc0022b18a29885e9db8e30089"},
	} {
		if got := LocationBucket(tt.location); got != tt.bucket {
			t.Errorf("LocationBucket(%q) = %q, want %q", tt.location, got, tt.bucket)
			continue
		}
		if got := Fingerprint("datadog", "sre", LocationBucket(tt.location)); got != tt.want {
			t.Errorf("Fingerprint for %q = %s, want %s", tt.location, got, tt.want)
		}
	}
}
