package schema

import "encoding/json"

const SubscriptionAnnotationName = "SubscriptionAnnotation"

type SubscriptionAnnotation struct {
	Events []string `json:"events,omitempty"`
}

func (SubscriptionAnnotation) Name() string {
	return SubscriptionAnnotationName
}

func Subscriptions(events ...string) SubscriptionAnnotation {
	return SubscriptionAnnotation{Events: events}
}

func decodeSubscriptionAnnotation(raw map[string]any) (*SubscriptionAnnotation, bool) {
	v, ok := raw[SubscriptionAnnotationName]
	if !ok {
		return nil, false
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, false
	}
	var ann SubscriptionAnnotation
	if err := json.Unmarshal(b, &ann); err != nil {
		return nil, false
	}
	return &ann, true
}
