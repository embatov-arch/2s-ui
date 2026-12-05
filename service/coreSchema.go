package service

import (
    "encoding/json"
    "fmt"
)

// NativeSchema is a read-only view of the same registries used by the panel.
func (s *ConfigService) NativeSchema(section string) (json.RawMessage, error) {
    if corePtr == nil {
        return nil, fmt.Errorf("core registry is not initialized")
    }
    data, err := corePtr.NativeSchema(section)
    return json.RawMessage(data), err
}
