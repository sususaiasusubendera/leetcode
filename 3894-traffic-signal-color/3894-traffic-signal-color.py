class Solution:
    def trafficSignal(self, timer: int) -> str:
        if not timer:
            return "Green"
        elif timer == 30:
            return "Orange"
        elif 30 < timer <= 90:
            return "Red"
        else:
            return "Invalid"

# string
# time: O(1)
# space: O(1)