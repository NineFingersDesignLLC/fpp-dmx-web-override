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
    foreach (['Input','Output'] as $field) {
        if (!preg_match('~^/dev/ttyAMA[0-9]{1,2}$~D', $config[$field]) || !file_exists($config[$field])) {
            throw new RuntimeException('Select an available Pi UART for each module.');
        }
    }
    if ($config['Input'] === $config['Output']) {
        throw new RuntimeException('Choose different input and output ports.');
    }
    $worker = parse_url($config['Worker']);
    if (!filter_var($config['Worker'], FILTER_VALIDATE_URL)
        || ($worker['scheme'] ?? '') !== 'https' || isset($worker['user']) || isset($worker['pass'])) {
        throw new RuntimeException('Enter an HTTPS Worker URL without credentials.');
    }
    if (trim($worker['path'] ?? '', '/') !== '' || isset($worker['query']) || isset($worker['fragment'])) {
        throw new RuntimeException('Use the HTTPS hostname only.');
    }
    foreach (explode(',', $config['Ranges']) as $range) {
        if (!preg_match('/\A\s*(\d{1,3})\s*-\s*(\d{1,3})\s*\z/', $range, $bounds)
            || (int)$bounds[1] < 1 || (int)$bounds[2] > 512 || (int)$bounds[1] > (int)$bounds[2]) {
            throw new RuntimeException('Enter channel ranges from 1 through 512, such as 154-160,172-180.');
        }
    }
}

$dmxDefaultWorker = 'https://dmx-control.jasonrapp7.workers.dev';
$configPath = '/home/fpp/media/config/plugin.fpp-dmx-web-override/direct.json';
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
            $workerURL = array_key_exists('workerURL', $_POST)
                ? dmxBridgeField('workerURL') : ($config['Worker'] ?? '');
            $next = [
                'Input' => dmxBridgeField('Input'),
                'Output' => dmxBridgeField('Output'),
                'Worker' => $workerURL === '' ? $dmxDefaultWorker : $workerURL,

                'Ranges' => dmxBridgeField('channelRanges'),
                'OverrideUntil' => (int)($config['OverrideUntil'] ?? 0),
            ];
            $message = 'Settings saved. The bridge reloads automatically. Verify output with a fixture before use.';
        } elseif ($action === 'test' || $action === 'schedule') {
            $next['OverrideUntil'] = $action === 'test' ? time() + 900 : 0;
            $message = $action === 'test' ? 'Test override enabled for 15 minutes.' : 'Returned to the FPP show schedule.';
        } else {
            throw new RuntimeException('Unknown bridge action.');
        }
        dmxBridgeValidate($next + ['Input' => '', 'Worker' => '', 'Output' => '', 'Ranges' => '']);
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
<p>Pi 4 · Direct DMX · 512 channels. Connect the show controller to DMX IN and the fixtures to DMX OUT. Use two separate U183 modules.</p>
<?php
$ports = glob('/dev/ttyAMA[0-9]*') ?: [];
$dmxDetected = [];
foreach ($ports as $dmxPort) {
    $dmxNode = basename((string)realpath('/sys/class/tty/'.basename($dmxPort).'/device/of_node'));
    if (substr($dmxNode, -6) === '201000') $dmxDetected['Input'] = $dmxPort;
    if (substr($dmxNode, -6) === '201600') $dmxDetected['Output'] = $dmxPort;
}
$dmxSetupFile = '/var/lib/fpp-dmx-web-override-setup.txt';
if (count($dmxDetected) < 2) {
    $report = is_readable($dmxSetupFile) ? explode("\n", trim(file_get_contents($dmxSetupFile)), 2) : [];
    $details = $report[1] ?? 'No persistent installation report. Update the plugin or run Reinstall.';
    $bootFile = '/proc/sys/kernel/random/boot_id';
    if (strpos($details, 'Reboot required.') === 0 && is_readable($bootFile)
        && trim(file_get_contents($bootFile)) !== $report[0]) {
        $details = 'Reboot completed. Check the UART overlay and pin assignments before rebooting again. ' . substr($details, 16);
    }
?>
<div class="alert alert-warning" role="alert">
<strong>Detected <?= count($ports) ?> serial port(s). Missing <?= dmxBridgeEscape(implode(' and ', array_diff_key(['Input'=>'UART0','Output'=>'UART3'], $dmxDetected))) ?>.</strong>
<br><?= nl2br(dmxBridgeEscape($details)) ?>
</div>
<?php } else { ?>
<p class="alert alert-success">UART0 and UART3 detected. Verify the selected ports match your wiring before saving.</p>
<?php } ?>
<form method="post" class="mb-4">
<?php foreach (['Input'=>'DMX IN from the show controller', 'Output'=>'DMX OUT to fixtures'] as $side=>$title) { ?>
<div class="mb-3">
<label class="fw-bold" for="dmx<?= $side ?>"><?= $title ?></label>
<select id="dmx<?= $side ?>" name="<?= $side ?>" class="form-control" required aria-describedby="hint<?= $side ?>">
<option value="">Choose a Pi serial port</option>
<?php foreach ($ports as $port) {
    $node = basename((string)realpath('/sys/class/tty/'.basename($port).'/device/of_node'));
    $hint = substr($node,-6) === ('201000') ? ' — UART0, GPIO14/15' : (substr($node,-6) === ('201600') ? ' — UART3, GPIO4/5' : '');
?>
<option value="<?= dmxBridgeEscape($port) ?>" <?= ($config[$side] ?? $dmxDetected[$side] ?? '')===$port?'selected':'' ?>><?= dmxBridgeEscape($port.$hint) ?></option>
<?php } ?>
</select>
<div id="hint<?= $side ?>">Detected ports do not confirm module wiring.
<?= $side==='Input'?'Use UART0 RX on GPIO15, physical pin 10.':'Use UART3 TX on GPIO4, physical pin 7.' ?>
&nbsp;Check the wiring guide if the port has no UART label. Do not assign this port to another FPP output.</div>
</div>
<?php } ?>
<p id="dmxConflict" class="alert alert-warning" role="alert" hidden>IN and OUT use the same port. Select UART0 for IN and UART3 for OUT with the standard Pi 4 wiring.</p>
<script>
(function () {
    const input = document.getElementById('dmxInput');
    const output = document.getElementById('dmxOutput');
    const warning = document.getElementById('dmxConflict');
    function validatePorts() {
        const duplicate = input.value !== '' && input.value === output.value;
        warning.hidden = !duplicate;
        output.setCustomValidity(duplicate ? warning.textContent : '');
    }
    input.addEventListener('change', validatePorts);
    output.addEventListener('change', validatePorts);
    validatePorts();
})();
</script>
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
    <?php $dmxWorker = ($config['Worker'] ?? '') ?: $dmxDefaultWorker; ?>
    <p class="mb-2"><strong><?= rtrim($dmxWorker, '/') === $dmxDefaultWorker ? 'Shared development service' : 'Custom service' ?></strong>
        &mdash; Bridges using the same service can receive the same visitor commands. Use a separate service for independent shows.</p>
    <details class="mb-3">
        <summary>Advanced settings</summary>
        <label class="fw-bold mt-2" for="worker-url">Cloudflare Worker URL</label>
        <input class="form-control" id="worker-url" name="workerURL" type="url" maxlength="512"
               aria-describedby="worker-url-hint" placeholder="<?= dmxBridgeEscape($dmxDefaultWorker) ?>"
               value="<?= dmxBridgeEscape($dmxWorker) ?>">
        <div id="worker-url-hint" class="mt-1">
            The Pi connects directly to the shared development service by default.
            For a separate deployment, copy the HTTPS hostname from your visitor page.
            Omit paths, PINs and query strings. The Pi adds <code>/api/spotlight</code>.
            Clear this field and save to restore the default.
        </div>
    </details>
    <button class="btn btn-primary" name="bridgeAction" value="save">Save bridge settings</button>
</form>
<h3>Show schedule</h3>
<?php if ($until > time()) { ?>
<p>Test override enabled until <?= dmxBridgeEscape(date('H:i:s T', $until)) ?>.</p>
<?php } else { ?>
<p>The bridge follows scheduled FPP playlists.</p>
<?php } ?>
<p>Save settings first. Full 512-channel show input is required even during a test. A test lets visitors control allowed channels outside scheduled playback for 15 minutes. Return to the show schedule to end it early.</p>
<form method="post">
    <button class="btn btn-secondary" name="bridgeAction" value="test">Start 15-minute test override</button>
    <button class="btn btn-secondary" name="bridgeAction" value="schedule">Return to show schedule</button>
</form>

