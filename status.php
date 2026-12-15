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

function dmxBridgeWorkerOrigin($url)
{
    if (!is_string($url)) {
        throw new RuntimeException('Invalid Worker URL.');
    }
    $worker = parse_url($url);
    if (!filter_var($url, FILTER_VALIDATE_URL)
        || ($worker['scheme'] ?? '') !== 'https' || isset($worker['user']) || isset($worker['pass'])) {
        throw new RuntimeException('Enter an HTTPS Worker URL without credentials.');
    }
    if (trim($worker['path'] ?? '', '/') !== '' || isset($worker['query']) || isset($worker['fragment'])) {
        throw new RuntimeException('Use the HTTPS hostname only.');
    }
    return rtrim($url, '/');
}

function dmxBridgeValidate($config)
{
    foreach (!empty($config['IgnoreInput']) ? ['Output'] : ['Input','Output'] as $field) {
        if (!preg_match('~^/dev/ttyAMA[0-9]{1,2}$~D', $config[$field]) || !file_exists($config[$field])) {
            throw new RuntimeException('Select an available Pi UART for each module.');
        }
    }
    if (empty($config['IgnoreInput']) && $config['Input'] === $config['Output']) {
        throw new RuntimeException('Choose different input and output ports.');
    }
    dmxBridgeWorkerOrigin($config['Worker']);
    foreach (explode(',', $config['Ranges']) as $range) {
        if (!preg_match('/\A\s*(\d{1,3})\s*-\s*(\d{1,3})\s*\z/', $range, $bounds)
            || (int)$bounds[1] < 1 || (int)$bounds[2] > 512 || (int)$bounds[1] > (int)$bounds[2]) {
            throw new RuntimeException('Enter channel ranges from 1 through 512, such as 154-160,172-180.');
        }
    }
}

$licenseOrigin = 'https://dmx-web-override-pi.jasonrapp7.workers.dev';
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
                'IgnoreInput' => dmxBridgeField('ignoreInput') === '1',
                'Input' => dmxBridgeField('Input'),
                'Output' => dmxBridgeField('Output'),
                'Worker' => $workerURL === '' ? $dmxDefaultWorker : $workerURL,

                'Ranges' => dmxBridgeField('channelRanges'),
                'OverrideUntil' => (int)($config['OverrideUntil'] ?? 0),
            ];
            $show = dmxBridgeField('licenseShow');
            if ($show !== '') {
                if (!preg_match('~^[a-z0-9][a-z0-9-]{2,39}$~D', $show)) {
                    throw new RuntimeException('Check your licensed show ID.');
                }
                $next['Show'] = $show;
                $next['Worker'] = $licenseOrigin;
                $code = dmxBridgeField('activation');
                $keyPath = dirname($configPath) . '/install.key';
                if (!is_file($keyPath)) {
                    $oldMask = umask(0077);
                    try {
                        if (file_put_contents($keyPath, bin2hex(random_bytes(32)), LOCK_EX) !== 64) {
                            throw new RuntimeException('Cannot save installation credential.');
                        }
                    } finally { umask($oldMask); }
                }
                $device = (string)file_get_contents($keyPath);
                if (!preg_match('/^[0-9a-f]{64}$/D', $device)) throw new RuntimeException('Invalid installation credential.');
                $next['Device'] = $device;
                if ($code !== '' || ($config['Show'] ?? '') !== $show || ($config['Device'] ?? '') !== $device) {
                    dmxBridgeValidate($next);
                    if ($code === '') throw new RuntimeException('Enter the activation code issued for this show.');
                    if (!function_exists('curl_init')) throw new RuntimeException('Activation needs PHP cURL.');
                    $ch = curl_init($licenseOrigin . '/s/' . $show . '/api/activate');
                    curl_setopt_array($ch, [CURLOPT_POST => true, CURLOPT_RETURNTRANSFER => true,
                        CURLOPT_TIMEOUT => 10, CURLOPT_FOLLOWLOCATION => false,
                        CURLOPT_HTTPHEADER => ['Content-Type: application/json'],
                        CURLOPT_POSTFIELDS => json_encode(['code'=>$code,'device'=>$device,'platform'=>'FPP'])]);
                    $answer = json_decode((string)curl_exec($ch), true);
                    $status = curl_getinfo($ch,CURLINFO_HTTP_CODE);
                    curl_close($ch);
                    if ($status !== 200 || empty($answer['paired'])) throw new RuntimeException('Activation failed. Check network, show ID and code. To move a license, transfer it first.');
                    $next['OverrideUntil'] = 0;
                }
            } elseif (!empty($config['Show']) || dmxBridgeField('activation') !== '') {
                throw new RuntimeException('Enter the licensed show ID. Clearing the field cannot release a pairing.');
            }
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
<?php
$dmxWorker = $config['Worker'] ?? '';
if ($dmxWorker === '') {
    $dmxWorker = $dmxDefaultWorker;
}
try {
    $dmxOrigin = dmxBridgeWorkerOrigin($dmxWorker);
} catch (RuntimeException $invalidWorker) {
    $dmxOrigin = null;
    $dmxWorker = is_string($dmxWorker) ? $dmxWorker : '';
}
?>
<p><strong>Show license</strong> · <a href="https://dmx-web-override-pi.jasonrapp7.workers.dev/signup/?platform=fpp" target="_blank" rel="noopener noreferrer">Sign up</a> · <a href="https://dmx-web-override-pi.jasonrapp7.workers.dev/signup/renew/?platform=fpp" target="_blank" rel="noopener noreferrer">Renew license</a> · <a href="https://dmx-web-override-pi.jasonrapp7.workers.dev/signup/terms/" target="_blank" rel="noopener noreferrer">Terms &amp; liability</a> · <a href="https://dmx-web-override-pi.jasonrapp7.workers.dev/signup/privacy/" target="_blank" rel="noopener noreferrer">Privacy</a></p>
<?php if (!empty($config['Show'])) {
    $showLink = $licenseOrigin . '/s/' . rawurlencode($config['Show']) . '/'; ?>
<nav class="mb-3"><strong>Licensed show · <?= dmxBridgeEscape($config['Show']) ?> · FPP</strong>
<a class="btn btn-primary" href="<?= dmxBridgeEscape($showLink) ?>" target="_blank" rel="noopener">Phone controls</a>
<a class="btn btn-outline-primary" href="<?= dmxBridgeEscape($showLink) ?>admin/controls/" target="_blank" rel="noopener">Fixture configuration</a></nav>
<?php } elseif ($dmxOrigin !== null) { ?>
<nav class="mb-3" aria-label="DMX web controls">
    <p class="mb-2">Web controls for <strong><?= dmxBridgeEscape($dmxOrigin) ?></strong>
        <?= $dmxOrigin === $dmxDefaultWorker ? '(shared development service)' : '' ?></p>
    <div class="d-flex flex-wrap gap-2">
        <a class="btn btn-primary" target="_blank" rel="noopener noreferrer" href="<?= dmxBridgeEscape($dmxOrigin) ?>/chauvet/">Phone controls</a>
        <a class="btn btn-outline-primary" target="_blank" rel="noopener noreferrer" href="<?= dmxBridgeEscape($dmxOrigin) ?>/chauvet/admin/">Admin panel</a>
        <a class="btn btn-outline-primary" target="_blank" rel="noopener noreferrer" href="<?= dmxBridgeEscape($dmxOrigin) ?>/chauvet/admin/controls/">Fixture and control configuration</a>
    </div>
    <small>These links update when you save a different Worker URL under Advanced settings.</small>
</nav>
<?php } else { ?>
<p class="alert alert-warning">To enable web links, save a valid HTTPS Worker URL under Advanced settings.</p>
<?php } ?>
<?php if ($message !== '') { ?>
<p class="alert alert-success" role="status"><?= dmxBridgeEscape($message) ?></p>
<?php } ?>
<?php if ($error !== '') { ?>
<p class="alert alert-danger" role="alert"><?= dmxBridgeEscape($error) ?></p>
<?php } ?>
<p>Pi 4 · Direct DMX · 512 channels. Connect fixtures to DMX OUT. For pass-through, connect the show controller to a separate U183 on DMX IN.</p>
<?php
$ports = glob('/dev/ttyAMA[0-9]*') ?: [];
$dmxDetected = [];
foreach ($ports as $dmxPort) {
    $dmxNode = basename((string)realpath('/sys/class/tty/'.basename($dmxPort).'/device/of_node'));
    if (substr($dmxNode, -6) === '201000') $dmxDetected['Input'] = $dmxPort;
    if (substr($dmxNode, -6) === '201600') $dmxDetected['Output'] = $dmxPort;
}
$dmxSetupFile = '/var/lib/fpp-dmx-web-override-setup.txt';
if (!isset($dmxDetected['Output']) || (empty($config['IgnoreInput']) && !isset($dmxDetected['Input']))) {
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
<p class="alert alert-success">Required UARTs detected. Verify the selected ports match your wiring before saving.</p>
<?php } ?>
<form id="dmxBridgeSettings" method="post" class="mb-4">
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
    <fieldset class="mb-3"><legend>Show license</legend>
    <label for="licenseShow">Show ID</label>
    <input class="form-control" id="licenseShow" name="licenseShow" maxlength="40" value="<?= dmxBridgeEscape($config['Show'] ?? '') ?>">
    <small>Enter the show ID from your license. Leave blank to keep an existing development setup.</small><br>
    <label for="activation">Activation code</label>
    <input class="form-control" type="password" id="activation" name="activation" autocomplete="off">
    <small>Enter once when pairing. Leave blank to keep your pairing. Moving from Pi Only requires a new code from Transfer installation. FPP controls the schedule.</small></fieldset>
    <?php if (empty($config['Show'])) { ?>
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
    <?php } ?>
    <p class="mb-2">Save all settings below the live DMX viewer under <a href="#dmxInputSchedule">Input and show schedule</a>.</p>
</form>
<details id="dmx-view" class="border rounded p-3 my-3">
<summary class="fw-bold">Live DMX command viewer</summary>
<p class="mt-2">Read only · Updates twice per second. Save settings first. Web only means the Pi is generating DMX independently.</p>
<div id="dmx-health" class="alert alert-secondary" role="status">Waiting for the local bridge…</div>
<div id="dmx-counts" class="mb-2"></div>
<div class="d-flex gap-2 flex-wrap align-items-center mb-2">
<label for="dmx-range">Watch channels</label>
<select id="dmx-range" class="form-select w-auto">
<option value="saved">Allowed channels</option>
<option value="all">All 512 channels</option>
</select>
<button class="btn btn-outline-secondary" type="button" id="dmx-hold">Pause display</button>
</div>
<div class="table-responsive" style="max-height:22rem;overflow:auto">
<table class="table table-sm table-striped align-middle text-end mb-0" style="font-variant-numeric:tabular-nums">
<thead class="table-light sticky-top"><tr><th>Channel</th><th>DMX IN</th><th>Web override</th><th>DMX OUT</th></tr></thead>
<tbody id="dmx-rows"></tbody></table></div>
<small>Web override shows fresh, allowed commands. A dash means no current value. OUT reflects completed Pi serial writes. Confirm physical reception at the fixture.</small>
</details>
<script>
(function(){
 const el=id=>document.getElementById('dmx-'+id);
 const view=el('view'),health=el('health'),counts=el('counts'),rows=el('rows'),range=el('range'),hold=el('hold');
 let paused=false,busy=false,last=null,prev=null,rate=null;
 function clear(message){
   health.className='alert alert-warning';health.textContent=message;
   counts.textContent='';rows.replaceChildren();last=prev=rate=null;
 }
 function render(s){
   const fresh=t=>t>0 && s.Sample>=t && s.Sample-t<250;
   const rx=fresh(s.LastRX),tx=fresh(s.LastTX);
   health.className='alert '+(tx?'alert-success':'alert-warning');
   health.textContent=(s.IgnoreInput?'XLR input ignored':rx?'Receiving DMX':fresh(s.LastByte)?'Serial traffic · waiting for a complete DMX frame':'No recent DMX input')+
    ' · '+(tx?'Sending DMX · '+(s.Source||''):'No recent output')+' · Web: '+s.Web;
   counts.textContent='Serial bytes '+s.Bytes+' · RX '+s.RX+' frames'+(rate===null?'':' ('+rate+' fps)')+' · TX '+s.TX+' frames · Write failures '+s.Failures;
   const channels=new Set();
   if(range.value==='all'){for(let i=1;i<=512;i++)channels.add(i)}
   else for(const pair of s.Ranges.split(',')){
     const [a,b]=pair.split('-').map(Number);
     if(a>=1&&b<=512)for(let i=a;i<=b;i++)channels.add(i);
   }
   const list=[...channels].sort((a,b)=>a-b);
   if(rows.children.length!==list.length){
     const frag=document.createDocumentFragment();
     for(const i of list){const tr=document.createElement('tr');for(let j=0;j<4;j++)tr.insertCell();frag.append(tr)}
     rows.replaceChildren(frag);
   }
   list.forEach((i,k)=>{
     const row=rows.children[k],cmd=s.Commands[i];
     row.classList.toggle('table-info',cmd!==undefined);
     [i,rx&&i<=(s.InputSlots??512)?s.Input[i]:'—',cmd===undefined?'—':cmd,tx&&i<=(s.OutputSlots??512)?s.Output[i]:'—'].forEach((v,j)=>{
       if(row.cells[j].textContent!==String(v))row.cells[j].textContent=v;
     });
   });
 }
 async function refresh(){
   if(busy||paused||!view.open||document.hidden)return;
   busy=true;
   const controller=new AbortController(),timer=setTimeout(()=>controller.abort(),2500);
   try{
     const r=await fetch('plugin.php?plugin=fpp-dmx-web-override&page=monitor.php&nopage=1',{cache:'no-store',signal:controller.signal});
     if(!r.ok)throw Error();
     const s=await r.json();
     if(paused||!view.open)return;
     if(s.Error){clear(s.Error);return}
     if(prev&&s.Sample>prev.Sample&&s.RX>=prev.RX)rate=Math.round(1000*(s.RX-prev.RX)/(s.Sample-prev.Sample));
     else rate=null;
     prev=last=s;render(s);
   }catch(e){if(!paused)clear('Local monitor unavailable. Check the plugin installation and FPP connection.')}
   finally{clearTimeout(timer);busy=false}
 }
 hold.onclick=()=>{paused=!paused;hold.textContent=paused?'Resume display':'Pause display';if(!paused)refresh()};
 range.onchange=()=>{if(last)render(last)};
 view.ontoggle=refresh;
 setInterval(refresh,500);
})();
</script>
<h3 id="dmxInputSchedule">Input and show schedule</h3>
<div class="mb-3">
<label class="fw-bold"><input type="checkbox" form="dmxBridgeSettings" name="ignoreInput" id="ignoreInput" value="1" <?= !empty($config['IgnoreInput']) ? 'checked' : '' ?>> Ignore XLR input</label>
<p>Check for web-only operation, even with a controller connected. This stops all show pass-through, including outside scheduled hours. Save to apply. Uncheck and save to restore automatic switching.</p>
<p>With no input for 250 ms or input ignored, a fresh web command generates 512 channels. All other channels go to zero. Releasing standalone control sends three zero frames and stops. Zero can move fixtures. Check the DMX chart and clear the movement area first.</p>
<button type="submit" form="dmxBridgeSettings" class="btn btn-primary" name="bridgeAction" value="save">Save bridge settings</button>
</div>
<script>
(function () {
    const input = document.getElementById('dmxInput');
    const output = document.getElementById('dmxOutput');
    const warning = document.getElementById('dmxConflict');
    function validatePorts() {
        const ignored = document.getElementById('ignoreInput').checked;
        input.required = !ignored;
        input.closest('.mb-3').hidden = ignored;
        const duplicate = !ignored && input.value !== '' && input.value === output.value;
        warning.hidden = !duplicate;
        output.setCustomValidity(duplicate ? warning.textContent : '');
    }
    document.getElementById('ignoreInput').addEventListener('change', validatePorts);
    input.addEventListener('change', validatePorts);
    output.addEventListener('change', validatePorts);
    validatePorts();
})();
</script>
<h4>FPP show schedule</h4>
<?php if ($until > time()) { ?>
<p>Test override enabled until <?= dmxBridgeEscape(date('H:i:s T', $until)) ?>.</p>
<?php } else { ?>
<p>The bridge follows scheduled FPP playlists.</p>
<?php } ?>
<p>Save settings first. No show input is needed. Take control on your phone after starting the test. A test lets visitors control allowed channels outside scheduled playback for 15 minutes. Return to the show schedule to end it early.</p>
<form method="post">
    <button class="btn btn-secondary" name="bridgeAction" value="test">Start 15-minute test override</button>
    <button class="btn btn-secondary" name="bridgeAction" value="schedule">Return to show schedule</button>
</form>


