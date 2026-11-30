package config

type Configs struct {
	DatabaseUrl string
	Workers     Workers
	ApiTimeout  int
}

type Workers struct {
	Worker      int
	WorkTimeout float64
}
