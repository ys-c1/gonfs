// Package xfer 做传输大小与吞吐估算。
package xfer

// Chunks 返回按大小切分的块数。
func Chunks(total, chunk int) int {
	if total <= 0 || chunk <= 0 {
		return 0
	}
	return (total + chunk - 1) / chunk
}

// Throughput 返回每秒字节数。
func Throughput(bytes int, elapsedMs int) float64 {
	if bytes <= 0 || elapsedMs <= 0 {
		return 0
	}
	return float64(bytes) * 1000 / float64(elapsedMs)
}
