package s3

type Config struct {
	Endpoint              string
	AccessKeyID           string
	SecretAccessKey       string
	Region                string
	UseSSL                bool
	BucketName            string
	ForceVirtualHostStyle bool
}
