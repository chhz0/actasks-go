package serializer

import "encoding/json"

// JSONSerializer 实现 JSON 序列化和反序列化
type JSONSerializer struct{}

func NewJSONSerializer() *JSONSerializer {
	return &JSONSerializer{}
}

// Serialize 将对象序列化为字节数组
func (s *JSONSerializer) Serialize(obj any) ([]byte, error) {
	return json.Marshal(obj)
}

// Deserialize 将字节数组反序列化为对象
func (s *JSONSerializer) Deserialize(data []byte, obj any) error {
	return json.Unmarshal(data, obj)
}

// Type 返回序列化器的类型
func (s *JSONSerializer) Type() string {
	return "json"
}
