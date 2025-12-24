package scraper

import "testing"

func TestExtractIDFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		htmlBody string
		want     string
		wantErr  bool
	}{
		{
			name:     "Meta Tag",
			htmlBody: `<html><head><meta itemprop="channelId" content="UC123"></head></html>`,
			want:     "UC123",
			wantErr:  false,
		},
		{
			name:     "JSON Blob",
			htmlBody: `<html><body><script>var ytInitialData = {"channelId":"UC456"}</script></body></html>`,
			want:     "UC456",
			wantErr:  false,
		},
		{
			name:     "Canonical Link",
			htmlBody: `<html><head><link rel="canonical" href="https://www.youtube.com/channel/UC789"></head></html>`,
			want:     "UC789",
			wantErr:  false,
		},
		{
			name:     "Not Found",
			htmlBody: `<html><body>No channel ID here</body></html>`,
			want:     "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExtractIDFromHTML(tt.htmlBody)
			if (err != nil) != tt.wantErr {
				t.Errorf("ExtractIDFromHTML() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ExtractIDFromHTML() = %v, want %v", got, tt.want)
			}
		})
	}
}
