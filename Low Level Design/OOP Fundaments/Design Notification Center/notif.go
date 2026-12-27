// Define an Alert interface with Channel() and Render().
//
// Implement EmailAlert, SmsAlert, and PushAlert with the unexported
// target field used by the provided composite literals below.
// NotificationCenter is provided. Do not modify it.

type Alert interface {
	Channel() string
	Render(msg string) string
}

type EmailAlert struct {
	target string
}

func (e EmailAlert) Channel() string {
	return "email"
}

func (e EmailAlert) Render(msg string) string {
	return fmt.Sprintf("%s to %s: %s", strings.ToUpper(e.Channel()), e.target, msg)
}

type SmsAlert struct {
	target string
}

func (s SmsAlert) Channel() string {
	return "sms"
}

func (s SmsAlert) Render(msg string) string {
	if len(msg) > 20 {
		msg = msg[0:20]
	}
	return fmt.Sprintf("%s to %s: %s",  strings.ToUpper(s.Channel()), s.target, msg)
}

type PushAlert struct {
	target string
}

func (p PushAlert) Channel() string {
	return "push"
}

func (p PushAlert) Render(msg string) string {
	return fmt.Sprintf("%s to %s: %s", strings.ToUpper(p.Channel()), p.target, strings.ToUpper(msg))
}

type NotificationCenter struct {
	channels []Alert
}

func Constructor() NotificationCenter {
	return NotificationCenter{channels: []Alert{}}
}

func (center *NotificationCenter) channelAt(index int) Alert {
	if index < 0 || index >= len(center.channels) {
		return nil
	}
	return center.channels[index]
}

func (center *NotificationCenter) AddEmail(to string) int {
	center.channels = append(center.channels, EmailAlert{target: to})
	return len(center.channels) - 1
}

func (center *NotificationCenter) AddSms(phone string) int {
	center.channels = append(center.channels, SmsAlert{target: phone})
	return len(center.channels) - 1
}

func (center *NotificationCenter) AddPush(device string) int {
	center.channels = append(center.channels, PushAlert{target: device})
	return len(center.channels) - 1
}

func (center *NotificationCenter) Count() int {
	return len(center.channels)
}

func (center *NotificationCenter) ChannelOf(index int) string {
	channel := center.channelAt(index)
	if channel == nil {
		return "UNKNOWN"
	}
	return channel.Channel()
}

func (center *NotificationCenter) Send(index int, message string) string {
	channel := center.channelAt(index)
	if channel == nil {
		return "UNKNOWN"
	}
	return channel.Render(message)
}

func (center *NotificationCenter) SendAll(message string) []string {
	results := make([]string, 0, len(center.channels))
	for _, channel := range center.channels {
		results = append(results, channel.Render(message))
	}
	return results
}