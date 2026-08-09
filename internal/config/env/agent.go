package env

type Config struct {
	Address        string `env:"ADDRESS,required"`
	ReportInterval *int   `env:"REPORT_INTERVAL"`
	PollInterval   *int   `env:"POLL_INTERVAL"`
}
