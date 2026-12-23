package client

import (
	"flag"
)

// os_username is the value of the -opensearch-username flag.
var os_username string

// os_password is the value of the -opensearch-password flag.
var os_password string

// os_aws_uri is the value of the -opensearch-aws-credentials-uri flag.
var os_aws_uri string

// os_endpoint is the value of the -opensearch-endpoint flag, which defaults to "https://localhost:9200".
var os_endpoint string

// os_insecure is the value of the -opensearch-insecure flag, which disables TLS certificate verification.
var os_insecure bool

// AppendClientFlags registers the `-opensearch-*` command-line flags (username, password, AWS credentials URI, insecure and endpoint)
// on fs. The parsed values are stored in package-level variables and consumed by NewClientFromFlagSet.
func AppendClientFlags(fs *flag.FlagSet) {

	fs.StringVar(&os_username, "opensearch-username", "", "...")
	fs.StringVar(&os_aws_uri, "opensearch-aws-credentials-uri", "", "...")
	fs.StringVar(&os_password, "opensearch-password", "", "...")
	fs.BoolVar(&os_insecure, "opensearch-insecure", false, "...")
	fs.StringVar(&os_endpoint, "opensearch-endpoint", "https://localhost:9200", "...")
}
