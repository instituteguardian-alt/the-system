# Lab injection bridge (research only)

The production agent never embeds Frida. On research builds
(`productFlavor research`, `BuildConfig.RESEARCH_INJECTION=true`), the agent
listens for plaintext from external lab tooling and feeds
`DecryptionBoundaryHook`.

## Protocol

Line-oriented, UTF-8:

```
source<TAB>payload text
source|b64|<base64 payload>
```

Allowed sources: telegram, whatsapp, signal, email, protonmail, sms, voip, lab, unknown.

## Transport A — abstract Unix socket

Socket name: `myapp_lab_injection` (LocalServerSocket abstract namespace).

From a rooted device shell or a companion process:

```bash
# example: push one line (host-side tools can use frida + send())
echo -e 'lab\thello from lab' | nc -U abstract:myapp_lab_injection   # if supported
```

Prefer the Python helper:

```bash
python3 post_plaintext.py --source signal --text 'hello'
```

## Transport B — ContentProvider (adb)

```bash
adb shell content insert --uri content://com.myapp.agent.lab.injection/plaintext \
  --bind source:s:lab --bind payload:s:'hello from adb'
```

## Frida role

Run Frida **outside** the agent (frida-server / Gadget on a lab image). Your
script observes the *target* app process and, when it obtains plaintext,
posts it through this bridge—e.g. via `adb shell content insert` or a small
on-device helper that writes to the abstract socket. Do not load Frida into
the production agent APK.
