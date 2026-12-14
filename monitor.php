<?php
header('Content-Type: application/json; charset=utf-8');
header('Cache-Control: no-store');
$dmxLivePath = '/run/fpp-dmx-web-override/live.json';
$dmxSavedPath = '/home/fpp/media/config/plugin.fpp-dmx-web-override/direct.json';
$dmxSaved = json_decode((string)@file_get_contents($dmxSavedPath), true);
$dmxLive = json_decode((string)@file_get_contents($dmxLivePath), true);
if (empty($dmxSaved['Ranges'])) {
    echo json_encode(['Error'=>'Save your serial ports and allowed channels to start monitoring.']);
} elseif (!isset($dmxLive['Sample']) || abs(microtime(true)*1000 - $dmxLive['Sample']) > 2500) {
    echo json_encode(['Error'=>'No fresh data from the local bridge service. Check installation and service status.']);
} else {
    $dmxLive['Ranges'] = $dmxSaved['Ranges'];
    echo json_encode($dmxLive);
}
