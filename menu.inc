<?php
if ($menu === 'status') {
    $url = 'plugin.php?plugin=' . rawurlencode($plugin) . '&page=status.php';
    printf('<li><a href="%s">DMX Web Override Bridge</a></li>', htmlspecialchars($url, ENT_QUOTES, 'UTF-8'));
}
