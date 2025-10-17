package taskiq

// Serializer 定义序列化接口
type Serializer interface {
	// Serialize 将对象序列化为字节数组
	Serialize(obj any) ([]byte, error)

	// Deserialize 将字节数组反序列化为对象
	Deserialize(data []byte, obj any) error

	Type() string
}
