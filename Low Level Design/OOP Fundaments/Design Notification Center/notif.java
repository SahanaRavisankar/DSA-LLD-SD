// Define an abstract Alert class that stores the target and declares
// channel() and render().
//
// Implement EmailAlert, SmsAlert, and PushAlert as subclasses.
// NotificationCenter is provided. Do not modify it.

abstract class Alert {
    String device;
    abstract String channel();
    abstract String render(String msg);
}

class EmailAlert extends Alert {
    EmailAlert(String device) {
        this.device = device;
    }

    @Override
    String channel() {
        return "email";
    }

    @Override
    String render(String msg) {
        return String.format("%s to %s: %s", this.channel().toUpperCase(), this.device, msg);
    }
}

class SmsAlert extends Alert {
    SmsAlert(String device) {
        this.device = device;
    }

    @Override
    String channel() {
        return "sms";
    }

    @Override
    String render(String msg) {
        msg = msg.length() > 20 ? msg.substring(0, 20) : msg;
        return String.format("%s to %s: %s", this.channel().toUpperCase(), this.device, msg);
    }
}

class PushAlert extends Alert {
    PushAlert(String device) {
        this.device = device;
    }

    @Override
    String channel() {
        return "push";
    }

    @Override
    String render(String msg) {
        return String.format("%s to %s: %s", this.channel().toUpperCase(), this.device, msg.toUpperCase());
    }
}

class NotificationCenter {
    private final List<Alert> channels = new ArrayList<>();

    public NotificationCenter() {
    }

    private Alert channelAt(int index) {
        if (index < 0 || index >= channels.size()) {
            return null;
        }
        return channels.get(index);
    }

    public int addEmail(String to) {
        channels.add(new EmailAlert(to));
        return channels.size() - 1;
    }

    public int addSms(String phone) {
        channels.add(new SmsAlert(phone));
        return channels.size() - 1;
    }

    public int addPush(String device) {
        channels.add(new PushAlert(device));
        return channels.size() - 1;
    }

    public int count() {
        return channels.size();
    }

    public String channelOf(int index) {
        Alert channel = channelAt(index);
        return channel == null ? "UNKNOWN" : channel.channel();
    }

    public String send(int index, String message) {
        Alert channel = channelAt(index);
        return channel == null ? "UNKNOWN" : channel.render(message);
    }

    public String[] sendAll(String message) {
        String[] results = new String[channels.size()];
        for (int i = 0; i < channels.size(); i++) {
            results[i] = channels.get(i).render(message);
        }
        return results;
    }
}