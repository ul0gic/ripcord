// Does:  Defines Discord transport settings and the credential file name.
// Holds: The response budget scales with the requested page size.
package main

const (
	apiBase                   = "https://discord.com/api/v10"
	userAgent                 = "ripcord/0.1"
	maxBatchSize              = 100
	fallbackRequestsPerSecond = 3
	// Why: Discord Rate Limits, Global Rate Limit, allows up to 50 bot requests per second across routes.
	globalRequestsPerSecond = 50
	// Why: Budget 256 KiB per message for nested replies, embeds and metadata after decompression.
	maxPageBytes   = maxBatchSize * (256 << 10)
	discordEnvFile = ".discord.env"
)
