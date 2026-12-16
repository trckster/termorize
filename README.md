# Termorize

A vocabulary trainer for the web and Telegram. Translate, save, practice, and track your progress across devices.

**Bot:** [@termorize_bot](https://t.me/termorize_bot)  
**Website:** [termorize.daniil.online](https://termorize.daniil.online)

![Saved English–Italian vocabulary with mastery progress](docs/pictures/vocabulary.png)

---

## Install Termorize

Open the [installation page](https://termorize.daniil.online/install) on your phone. In the Telegram Mini App, go to **Settings → Open in browser to install**. Confirm the browser prompt or follow the steps for your device. No sign-in is required for installation.

The home screen icon opens Termorize in its own window. An active session takes you to Translation. Otherwise, sign in with Telegram or try a seven-day guest account. Use a regular browser tab for the Admin page.

Termorize needs an internet connection. If launch fails offline, reconnect and tap **Retry**. The app uses the normal website deployment and version checks. The service worker handles failed page loads and incoming push notifications. It does not cache account data.

## Features

- **Personal vocabulary** — Save, search, and track mastery for every word pair.
- **Idiom of the day** — Discover an idiom in any of the ten learning languages, translate its meaning with AI, and save it to vocabulary. Opt into Telegram delivery at 11:00 in your timezone.
- **Instant translation** — Translate across ten languages and save results in one click.
- **Smart exercises** — Practice with typed, multiple-choice, character, and matching quizzes.
- **Fill the Gap** — Complete sentences with saved words and idioms in your main learning language. Each new exercise uses a sentence you haven't seen for that word across web quizzes, collection practice and Telegram. Choose from four options below 70% mastery or type the missing expression at 70% and above.
- **Progress tracking** — Review exercise history, mastery changes, and activity charts.
- **Collections** — Build, reorder, filter, and share themed word sets.
- **Telegram bot** — Schedule synced daily exercises by count, timezone, and active hours.
- **Custom appearance** — Choose nine green, orange, and purple palettes, light or dark mode, and app languages.
- **Browser extension** — Translate selected text on ordinary web pages with `Alt+T`, then edit or save it. A context-menu fallback handles embedded cross-origin frames. On Google Translate, save the current pair with `Ctrl+S` or review it first with `Ctrl+E`. See [installation instructions](browser-extension/README.md).

## AI model settings

In a browser, administrators can open **Admin → AI models** to choose separate models for word clues, clue checks, idiom meanings and translations, vocabulary collections, gap exercises and their checks, word categorization, and primary and backup pronunciation. Saved settings are shared by the API and background jobs and apply to new AI requests. Existing cached content is retained. Restoring a built-in default removes only that task’s override.

The model list comes from OpenRouter and is filtered for the task’s API and JSON capabilities. Text models can use an optional reasoning effort; supported levels depend on the provider. Saved candidates use model sampling defaults, with no added output token limit. Speech settings include voice, response format, and the language instruction; a blank backup voice preserves the built-in per-language voices only with the original backup model. PCM conversion is available for the built-in 24 kHz Gemini TTS model; other models use MP3.

**Run paid test** makes one request with the candidate settings and the same production prompt. It does not save settings or generated content. Test results show the output or playable audio, elapsed time, the request, and usage/cost when reported. Up to five results per task remain in the page for comparison. Generation and validation are separate tasks, so a generation test does not run the validator or Google language detection. Ordinary translations and language detection continue to use Google Translate.

## Web Push setup

Web Push is optional. Leave `VAPID_PRIVATE_KEY` empty to keep notification controls hidden. To enable them, generate a P-256 key once in a trusted environment and save it as a backend secret.

```sh
node -e "console.log(require('node:crypto').generateKeyPairSync('ec', {namedCurve:'prime256v1'}).privateKey.export({format:'jwk'}).d)"
```

Set `VAPID_PRIVATE_KEY` to that value and `VAPID_CONTACT` to an operator email address without the `mailto:` prefix. Keep the key stable across deployments. The backend derives the public key for browsers. After key rotation, users need to reopen Settings and enable notifications again.

On HTTPS or localhost, sign in and open **Settings → Push notifications → Enable notifications**. On iPhone and iPad, first launch Termorize from the Home Screen. **Send test notification** targets this browser only, once every 30 seconds. Signing out disconnects this browser. Each browser needs its own opt-in.

The server stores the endpoint and encryption keys separately from anonymous install counts. Treat subscription data as sensitive. Backend code can call `services.SendPush(ctx, userID, message)` to reach all of a user's subscriptions. The service worker supports a notification body, a replacement tag, an optional app badge count and a destination of `/`, `/settings` or `/quiz`. There are no scheduled reminders yet.

## Screenshots

### Exercises

<table>
  <tr>
    <td width="50%">
      <img src="docs/pictures/exercise-characters.png" alt="Character exercise in progress in the Emerald dark theme">
    </td>
    <td width="50%">
      <img src="docs/pictures/exercise-matching.png" alt="Matching exercise in progress in the Emerald dark theme">
    </td>
  </tr>
  <tr>
    <td align="center">Character exercise</td>
    <td align="center">Matching exercise</td>
  </tr>
</table>

### Translation

![Daily idiom translated from English to Russian in the Emerald dark theme](frontend/public/images/daily-idiom-translation.png)

### Statistics

![Exercise and vocabulary statistics in the Emerald dark theme](docs/pictures/statistics.png)

### Settings

![Appearance settings with the Emerald palette and dark mode selected](docs/pictures/settings.png)
