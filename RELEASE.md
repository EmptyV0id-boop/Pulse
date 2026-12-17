Read CPU temperature and package power from LibreHardwareMonitor without enabling its web server. Choose Options → Logging Interval → 2s, then Options → Log Sensors. Keep LibreHardwareMonitor running and check Pulse Settings for Local CSV. Logs stay on your PC and grow while enabled.

Pulse prioritizes the Ryzen package reading over individual CCD readings. The existing local HTTP feed remains a fallback. This update leaves PresentMon and saved preferences in place.
