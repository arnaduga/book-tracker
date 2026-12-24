# Install Book tracker as an app on your phone

Goal: open Book tracker full screen from an icon on the home screen, like a native app.

The application is a Progressive Web App. It is installable only over **HTTPS** (or on `localhost`), so the installation
works against the deployed instance, not against `http://<ip>:8080`. See
[Use local HTTPS](use-local-https.md) to test against your computer.

> This has been checked on a desktop browser only. The steps below are the standard ones for each system and have not
> yet been tried on a real phone.

## Android (Chrome)

1. Open the application's HTTPS address in Chrome and sign in.
2. Open the menu (three dots) and choose **Install app** (or **Add to Home screen**).
3. Confirm. The icon appears on the home screen.

## iPhone and iPad (Safari)

1. Open the application's HTTPS address in Safari and sign in.
2. Press the **Share** button, then **Add to Home Screen**.
3. Confirm the name and press **Add**.

## Good to know

- The installed app needs the network: the data lives on the server. Offline it only shows the app shell and a
  "server unreachable" message.
- Updates arrive by themselves: files are fetched from the server first, so a new release is picked up at the next open.
- Signing in opens pocket-id; with passkeys the phone asks for your fingerprint or face as usual.
