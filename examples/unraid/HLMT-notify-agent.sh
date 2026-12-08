#!/bin/bash
# Unraid notification agent that copies Unraid notifications to syslog, so
# HLMT's "Unraid: alert / warning / notice" parsers can tag them.
#
# Install from the Unraid terminal:
#   cp HLMT-notify-agent.sh /boot/config/plugins/dynamix/notifications/agents/HLMT.sh
# then tick "Agents" for notices, warnings and alerts under
# Settings -> Notification Settings, and click Apply.
# Delete the file to stop it.
logger -t unraid-notify -- "$EVENT: $SUBJECT -- $DESCRIPTION"
