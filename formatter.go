package taskiq

type Formatter interface {
	ConvertM2BM(msg *Message) *BrokerMessage
	ConvertBytes2M(b []byte) *Message
}
