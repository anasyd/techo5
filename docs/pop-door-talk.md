# Echo Pop doorbell talk

Experimental build for churro. Keep the tablet available during testing. The Pop handles audio only. A ring or opening the camera view does not turn on the microphone.

## Set up

1. Use a Pop running the door talk build. Pair it with Home Assistant over the encrypted ESPHome API. Leave the microphone muted until you are ready to test.
2. On the Pop setup page open **Doorbell talk**. Enter the camera RTSP address, for example `rtsp://camera/Preview_01_sub`. Use the separate login fields. Enable **Allow doorbell talk** and save. Only enable this for trusted Home Assistant clients. Anyone able to press the answer button can request microphone access.
3. Keep RTSP traffic on a trusted private network with a route from the Pop to the doorbell. The camera must accept an ONVIF audio backchannel. Visitor audio must be mono G.711 PCMA or PCMU at 8 kHz. For AAC input, configure a local transcoder and enter its RTSP output in **Optional visitor audio relay**. The relay must be separately configured to receive the camera audio. The Pop does not forward the doorbell credentials to it.
4. Locate **Answer doorbell**, **End doorbell talk** and **Door talk status** under the Pop in Home Assistant. Add these to a dashboard using an Entities card. No change to the tablet video feed is required.
5. For voice, copy [the blueprint](../blueprints/automation/techo5/pop_answer_door.yaml) into `/config/blueprints/automation/techo5/`, reload automations and create one automation from it. Select all three entities from the same device. The Assist pipeline must handle Home Assistant conversation triggers and supply the matching device ID. Requests with missing or different device IDs cannot start a call through this blueprint.

## Live checks before relying on it

Use a consenting helper at the door. First press Answer while muted and verify the visitor hears nothing. Unmute and try again. Check for Connecting, the audible cue, red light and Talking. Verify speech in both directions and listen for echo. If the call fails, check camera stream format, backchannel support and LAN reachability.

Press End and confirm the microphone stops. Repeat with the hardware mute button. Test “answer the door” from the Pop and verify another device cannot start the call through the blueprint. During a call use the configured local hang-up word, End button or hardware mute. Normal Assist wake handling is suspended. Verify shutdown on a dropped stream and after the two-minute limit. Disable **Allow doorbell talk** to turn off the feature.
