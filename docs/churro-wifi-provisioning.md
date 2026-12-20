# Echo Pop Wi-Fi recovery provisioning

## Current state

The Echo Pop build is `-tags dot,cannoli,churro`. The `dot` build includes TECHO5's Improv BLE
provisioning component, and its current implementation offers Wi-Fi setup when the device has no
network. This is the smallest no-network path to verify on a Pop: a phone or computer with Bluetooth
can use Improv; Home Assistant is not required when using a compatible browser. The source wiring
shows that the code is compiled for this tag set, but this does not replace a hardware test of the
Pop's Bluetooth, button, and Wi-Fi join path.

The existing **sign-in hotspot** in `feature/portal` solves a different problem: it lets a phone
reach a captive sign-in page while the Echo is already connected to a hotel or guest Wi-Fi network.
The Pop currently has that hotspot disabled. It does not provide the requested setup access point
and a page for entering a new Wi-Fi network.

The Pop kernel configuration enables `cfg80211`, `mac80211`, and `mt7663s`; this makes an AP test
reasonable, but does not prove that the built driver, firmware, regulatory settings, and image can
run one. Check the live Pop before adding a boot-time AP. The existing setup page at
`http://<address>:8181/setup` also needs the Pop to have an IP address already.

## Desired recovery flow

If the Pop cannot join any saved network, or if the owner deliberately asks for setup mode, start a
temporary WPA2-protected AP. A small page reachable from that AP accepts the target SSID and
passphrase. Keep the current saved network until the candidate has associated and obtained an IP;
only then commit the new credentials and stop the AP. On failure, report the reason, retain the old
configuration, and leave setup mode available for another attempt. Stop an idle AP after a bounded
time. The AP should have no route to the Internet or other saved networks, and its password should
be unique per device.

The AP should be a temporary alternative to station mode at first. Concurrent AP + station mode
adds radio/channel complexity and is not needed for moving the Pop to another home.

## Bring-up gates

1. On the actual Pop, record the kernel, Wi-Fi driver, firmware name, and `iw phy` interface modes.
   Confirm `AP` is listed. Record the channel/interface combinations too.
2. With the Pop already booted and recoverable, manually start a temporary protected AP. Join it
   from a phone, get a DHCP lease, resolve the local setup name, submit a test network, and confirm
   station mode rejoins. Stop and remove the AP and verify that the existing saved configuration
   survives a failed attempt and a reboot.
3. Only after that succeeds, add the button/automatic trigger and a captive redirect. The trigger
   must not collide with the existing mute-button Improv gesture, and setup must have a physical
   cancel/timeout path.
4. Add automated tests for credential validation, failure rollback, successful commit, concurrent
   requests, timeout, and AP teardown. Keep driver/AP startup behind an explicit capability check;
   never make an unavailable AP look like successful onboarding.

## Hardware test matrix

| Case | Expected result |
|---|---|
| No saved Wi-Fi on cold start | BLE Improv remains available; AP mode is only enabled after the AP bring-up gate passes |
| Invalid target passphrase | Current config remains intact; user gets a retry message |
| Valid target Wi-Fi | Pop gets an address, saves the tested network, then stops setup AP |
| Wi-Fi unavailable during setup | AP remains available until timeout; current config is not overwritten |
| Owner invokes the physical recovery gesture | Setup can be reopened without erasing other TECHO5 state |
| Reboot after setup | Pop reconnects to the newly saved network and no setup AP is left running |

Until the Pop-specific hardware cases pass, describe Improv as the available code path and the AP
portal as a proposed feature. Do not tell an owner that the Pop currently creates its own setup Wi-Fi.
