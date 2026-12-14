<h2>DMX Web Override Bridge</h2>
<p>The bridge follows playlists started by the FPP scheduler. It releases DMX override when scheduled playback ends.</p>
<p>Use SSH to configure the gateway address, Worker URL, key, and allowed channels.</p>
<pre>sudo -u fpp /usr/local/bin/dmx-web-override-bridge -config /home/fpp/media/config/plugin.fpp-dmx-web-override/bridge.json setup
sudo systemctl restart fpp-dmx-web-override.service</pre>
<p>View the service status and recent bridge messages over SSH.</p>
<pre>systemctl status fpp-dmx-web-override.service
sudo journalctl -u fpp-dmx-web-override.service -n 50 --no-pager</pre>
