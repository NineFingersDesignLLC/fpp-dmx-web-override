<?php
function dmxBridgeEscape($value)
{
    return htmlspecialchars((string)$value, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8');
}

function dmxBridgeSameOrigin()
{
    $source = $_SERVER['HTTP_ORIGIN'] ?? $_SERVER['HTTP_REFERER'] ?? '';
    $scheme = empty($_SERVER['HTTPS']) || $_SERVER['HTTPS'] === 'off' ? 'http' : 'https';
    $expected = parse_url($scheme . '://' . ($_SERVER['HTTP_HOST'] ?? ''));
    $actual = parse_url($source);
    $defaultPort = $scheme === 'https' ? 443 : 80;
    return isset($expected['host'], $actual['host'], $actual['scheme'])
        && $actual['scheme'] === $scheme
        && strcasecmp($expected['host'], $actual['host']) === 0
        && ($expected['port'] ?? $defaultPort) === ($actual['port'] ?? $defaultPort);
}

function dmxBridgeField($name)
{
    return isset($_POST[$name]) && is_string($_POST[$name]) ? trim($_POST[$name]) : '';
}

function dmxBridgeSave($path, $config)
{
    $dir = dirname($path);
    $temp = tempnam($dir, 'bridge-');
    if ($temp === false) {
        throw new RuntimeException('Could not create a settings file.');
    }
    try {
        if (dirname($temp) !== $dir || !chmod($temp, 0600)
            || file_put_contents($temp, json_encode($config, JSON_THROW_ON_ERROR)) === false
            || !rename($temp, $path)) {
            throw new RuntimeException('Could not save bridge settings.');
        }
    } finally {
        if (is_file($temp)) {
            unlink($temp);
        }
    }
}

function dmxBridgeValidate($config)
{
    if (!filter_var($config['IP'], FILTER_VALIDATE_IP, FILTER_FLAG_IPV4)) {
        throw new RuntimeException('Enter an IPv4 gateway address.');
    }
    $worker = parse_url($config['Worker']);
    if (!filter_var($config['Worker'], FILTER_VALIDATE_URL)
        || ($worker['scheme'] ?? '') !== 'https' || isset($worker['user']) || isset($worker['pass'])) {
        throw new RuntimeException('Enter an HTTPS Worker URL without credentials.');
    }
    if (!preg_match('/\A[0-9a-fA-F]{64}\z/', $config['Key'])) {
        throw new RuntimeException('Enter the gateway’s 64-character key.');
    }
    foreach (explode(',', $config['Ranges']) as $range) {
        if (!preg_match('/\A\s*(\d{1,3})\s*-\s*(\d{1,3})\s*\z/', $range, $bounds)
            || (int)$bounds[1] < 1 || (int)$bounds[2] > 512 || (int)$bounds[1] > (int)$bounds[2]) {
            throw new RuntimeException('Enter channel ranges from 1 through 512, such as 154-160,172-180.');
        }
    }
}

$configPath = '/home/fpp/media/config/plugin.fpp-dmx-web-override/bridge.json';
$config = is_file($configPath) ? json_decode((string)file_get_contents($configPath), true) : [];
$config = is_array($config) ? $config : [];
$message = '';
$error = '';
if (($_SERVER['REQUEST_METHOD'] ?? 'GET') === 'POST') {
    $lock = null;
    try {
        if (!dmxBridgeSameOrigin()) {
            throw new RuntimeException('Reload this page directly from FPP before saving.');
        }
        $lock = fopen(dirname($configPath) . '/bridge.lock', 'c');
        if ($lock === false || !flock($lock, LOCK_EX)) {
            throw new RuntimeException('Could not lock bridge settings.');
        }
        $current = is_file($configPath) ? json_decode((string)file_get_contents($configPath), true) : [];
        $config = is_array($current) ? $current : [];
        $action = dmxBridgeField('bridgeAction');
        $next = $config;
        if ($action === 'save') {
            $ip = dmxBridgeField('gatewayIP');
            $key = dmxBridgeField('gatewayKey');
            if ($key === '' && $ip === ($config['IP'] ?? '')) {
                $key = $config['Key'] ?? '';
            }
            $next = [
                'IP' => $ip,
                'Worker' => dmxBridgeField('workerURL'),
                'Key' => $key,
                'Ranges' => dmxBridgeField('channelRanges'),
                'OverrideUntil' => (int)($config['OverrideUntil'] ?? 0),
            ];
            $message = 'Settings saved. The bridge will reload them automatically.';
        } elseif ($action === 'test' || $action === 'schedule') {
            $next['OverrideUntil'] = $action === 'test' ? time() + 900 : 0;
            $message = $action === 'test' ? 'Test override enabled for 15 minutes.' : 'Returned to the FPP show schedule.';
        } else {
            throw new RuntimeException('Unknown bridge action.');
        }
        dmxBridgeValidate($next + ['IP' => '', 'Worker' => '', 'Key' => '', 'Ranges' => '']);
        dmxBridgeSave($configPath, $next);
        $config = $next;
    } catch (RuntimeException $exception) {
        $message = '';
        $error = $exception->getMessage();
    } finally {
        if (is_resource($lock)) {
            fclose($lock);
        }
    }
}
$until = (int)($config['OverrideUntil'] ?? 0);
?>
<h2>DMX Web Override Bridge</h2>
<?php if ($message !== '') { ?>
<p class="alert alert-success" role="status"><?= dmxBridgeEscape($message) ?></p>
<?php } ?>
<?php if ($error !== '') { ?>
<p class="alert alert-danger" role="alert"><?= dmxBridgeEscape($error) ?></p>
<?php } ?>
<p>Connect one ESP32 gateway. Stop any Windows bridge using the same gateway before testing.</p>
<form method="post" class="mb-4">
    <div class="mb-3">
        <label class="fw-bold" for="gateway-ip">Gateway IPv4 address</label>
        <input class="form-control" id="gateway-ip" name="gatewayIP" required maxlength="15"
               aria-describedby="gateway-ip-hint" placeholder="e.g. 192.168.1.42"
               value="<?= dmxBridgeEscape($config['IP'] ?? '') ?>">
        <div id="gateway-ip-hint" class="mt-1">
            Enter the local IP of the ESP32 connected to your DMX line. Use the four numbers only, without a port.
            <br><strong>Where to find it</strong> &mdash; Run Gateway Finder on the show network or check your router’s connected devices.
            Match the ESP32 device ID. The Pi and the router have their own addresses.
        </div>
    </div>
    <div class="mb-3">
        <label class="fw-bold" for="worker-url">Cloudflare Worker URL</label>
        <input class="form-control" id="worker-url" name="workerURL" type="url" required maxlength="512"
               aria-describedby="worker-url-hint" placeholder="https://your-app.example.com"
               value="<?= dmxBridgeEscape($config['Worker'] ?? '') ?>">
        <div id="worker-url-hint" class="mt-1">
            Enter the HTTPS address of the app that supplies your visitor controls. Include only https:// and the hostname.
            The bridge adds <code>/api/spotlight</code> automatically.
            <br><strong>Where to find it</strong> &mdash; Copy the Worker URL from your Windows bridge or open your visitor page
            and copy the address up to the first slash after the hostname. Omit page paths, PINs and query strings.
        </div>
    </div>
    <div class="mb-3">
        <label class="fw-bold" for="gateway-key">Gateway key (OTA key)</label>
        <input class="form-control" id="gateway-key" name="gatewayKey" type="password"
               autocomplete="new-password" pattern="[0-9a-fA-F]{64}" aria-describedby="gateway-key-hint">
        <div id="gateway-key-hint" class="mt-1">
            Paste the ESP32’s private 64-character key (0–9 and A–F). This key signs commands. Your admin PIN is separate.
            <br><strong>Where to find it</strong> &mdash; Use your saved OTA key or connect the ESP32 to your computer by USB.
            In Arduino IDE, select its port, open Serial Monitor at 115200 baud and send uppercase <strong>O</strong> (the letter).
            Copy all 64 characters without timestamps or spaces. Keep the key private.
            <br><strong><?= !empty($config['Key']) ? 'Key saved. Leave blank to keep it for the same IP. Enter the key again if the IP changes.' : 'No key saved. Enter the key before saving.' ?></strong>
        </div>
    </div>
    <div class="mb-3">
        <label class="fw-bold" for="channel-ranges">Allowed DMX channels</label>
        <input class="form-control" id="channel-ranges" name="channelRanges" required maxlength="4096"
               aria-describedby="channel-ranges-hint" placeholder="154-159,172-180"
               value="<?= dmxBridgeEscape($config['Ranges'] ?? '') ?>">
        <div id="channel-ranges-hint" class="mt-1">
            List only the channels visitors may override on this DMX line (1–512). Separate ranges with commas.
            Use <code>158-158</code> for one channel.
            <br><strong>Where to find them</strong> &mdash; Check the start address and mode on each fixture’s display.
            Use its manual’s DMX chart to match each function to the web app’s admin layout.
            A six-channel fixture starting at 154 uses 154–159. Its fifth slot is channel 158.
            Enter <code>154-159,172-180</code> to allow both ranges while leaving 160–171 under show control.
        </div>
    </div>
    <button class="btn btn-primary" name="bridgeAction" value="save">Save bridge settings</button>
</form>
<h3>Show schedule</h3>
<?php if ($until > time()) { ?>
<p>Test override enabled until <?= dmxBridgeEscape(date('H:i:s T', $until)) ?>.</p>
<?php } else { ?>
<p>The bridge follows scheduled FPP playlists.</p>
<?php } ?>
<p>Save settings first. A test lets visitors control allowed channels outside scheduled playback for 15 minutes. Return to the show schedule to end it early.</p>
<form method="post">
    <button class="btn btn-secondary" name="bridgeAction" value="test">Start 15-minute test override</button>
    <button class="btn btn-secondary" name="bridgeAction" value="schedule">Return to show schedule</button>
</form>
