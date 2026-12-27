func trafficSignal(timer int) string {
    if timer == 0 {
        return "Green"
    } else if timer == 30 {
        return "Orange"
    } else if 30 < timer && timer <= 90 {
        return "Red"
    } else {
        return "Invalid"
    }
}

// string
// time: O(1)
// space: O(1)