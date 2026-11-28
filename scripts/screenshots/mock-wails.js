// Fake Wails backend for the documentation screenshots.
// Replaces window.go.main.App and window.runtime with sample data, so the real
// frontend (gui/frontend) can run in a normal browser. Player names are made up.
// Mode: ?mode=prediction shows the kill-prediction camera mode,
// ?update=1 shows the update notice.
(() => {
    const params = new URLSearchParams(location.search);
    const prediction = params.get('mode') === 'prediction';
    const updateAvailable = params.get('update') === '1';
    const listeners = {};

    const players = [
        // SteamID, name, team, slot, HP, armor, kills, deaths, weapon, money
        ['1', 'Falcon', 'CT', 1, 100, 100, 14, 9, 'weapon_m4a1_silencer', 3400],
        ['2', 'Nova', 'CT', 2, 76, 100, 11, 10, 'weapon_awp', 1250],
        ['3', 'Pixel', 'CT', 3, 100, 100, 9, 12, 'weapon_m4a1', 2900],
        ['4', 'Breeze', 'CT', 4, 32, 64, 7, 11, 'weapon_famas', 800],
        ['6', 'Viper', 'T', 6, 100, 100, 17, 8, 'weapon_ak47', 4100],
        ['7', 'Moss', 'T', 7, 88, 100, 12, 11, 'weapon_ak47', 2200],
        ['8', 'Kite', 'T', 8, 100, 100, 8, 13, 'weapon_galilar', 1550],
        ['9', 'Ember', 'T', 9, 54, 100, 10, 12, 'weapon_ak47', 3050],
        ['10', 'Rook', 'T', 10, 100, 0, 6, 14, 'weapon_deagle', 650],
    ].map(([SteamID, Name, Team, Slot, Health, Armor, Kills, Deaths, ActiveWeapon, Money]) =>
        ({ SteamID, Name, Team, Slot, Health, Armor, Kills, Deaths, ActiveWeapon, Money }));

    const encounters = [
        { Player1: 'Falcon', Player2: 'Viper', Distance: 412, Priority: 236.5, IsCurrentPlayer: true },
        { Player1: 'Nova', Player2: 'Moss', Distance: 1630, Priority: 181.0, IsCurrentPlayer: false },
        { Player1: 'Pixel', Player2: 'Ember', Distance: 940, Priority: 142.5, IsCurrentPlayer: false },
        { Player1: 'Breeze', Player2: 'Kite', Distance: 1210, Priority: 96.0, IsCurrentPlayer: false },
        { Player1: 'Pixel', Player2: 'Rook', Distance: 1480, Priority: 71.5, IsCurrentPlayer: false },
    ];

    const killChances = { '1': 0.41, '2': 0.12, '3': 0.18, '4': 0.05, '6': 0.47, '7': 0.21, '8': 0.09, '9': 0.15, '10': 0.04 };

    let running = false;
    const status = () => ({
        IsRunning: running,
        CurrentPlayer: running ? '6' : '',
        CurrentPlayerName: running ? 'Viper' : '',
        TotalSwitches: running ? 47 : 0,
        RoundPhase: running ? 'live' : '',
        AlivePlayers: running ? players.length : 0,
        RoundNumber: running ? 17 : 0,
        ScoreCT: running ? 8 : 0,
        ScoreT: running ? 8 : 0,
        CameraMode: prediction ? 'prediction' : 'encounter',
        KillChances: prediction && running ? killChances : null,
    });

    const settings = {
        awp_bonus: 30, scout_bonus: 15, ak47_bonus: 5, damage_dealt_bonus: 40,
        upset_victory_bonus: 150, sniper_kill_bonus: 100, damage_dealt_duration: 5,
        upset_victory_duration: 8, sniper_kill_duration: 5, max_encounter_distance: 1500,
        max_damage_dist_normal: 1500, max_damage_dist_sniper: 3000, min_health_loss: 20,
        vertical_diff_threshold: 250, kill_prediction: prediction, disable_update_check: false,
    };

    const version = '0.4.0';

    const ok = (v) => Promise.resolve(v);
    window.go = { main: { App: {
        StartAutoDirector: () => { running = true; return ok(); },
        StopAutoDirector: () => { running = false; return ok(); },
        GetStatus: () => ok(status()),
        GetPlayers: () => ok(running ? players : []),
        GetEncounters: () => ok(running ? encounters : []),
        GetStatistics: () => ok(running
            ? { SniperKills: 6, UpsetVictories: 3, DamageDetections: 38, KillFollows: 21, SwitchesPerMin: 2.4 }
            : {}),
        GetSettings: () => ok({ ...settings }),
        SaveSettings: () => ok(), ResetSettings: () => ok(),
        ExportSettings: () => ok(), ImportSettings: () => ok(),
        GetVersion: () => ok(version),
        CheckForUpdate: () => ok(updateAvailable
            ? { CurrentVersion: version, LatestVersion: '0.4.1', Available: true, CanInstall: true, Checked: true,
                ReleaseURL: 'https://github.com/zGLados/cs2-better-autodirector/releases/latest' }
            : { CurrentVersion: version, LatestVersion: version, Available: false, Checked: true }),
        InstallUpdate: () => ok(),
    } } };

    window.runtime = {
        EventsOnMultiple: (name, cb) => { (listeners[name] ||= []).push(cb); return () => {}; },
        EventsOff: () => {}, EventsOffAll: () => {}, BrowserOpenURL: () => {},
        EventsEmit: (name, ...data) => (listeners[name] || []).forEach((cb) => cb(...data)),
        LogPrint() {}, LogTrace() {}, LogDebug() {}, LogInfo() {}, LogWarning() {}, LogError() {}, LogFatal() {},
    };

    // Used by capture.mjs to fill the live log like a running match
    window.__playMatch = () => {
        const names = prediction
            ? ['Falcon', 'Moss', 'Viper']
            : ['Nova', 'Falcon', 'Ember', 'Viper'];
        names.forEach((n) => window.runtime.EventsEmit('switch_occurred', { ...status(), CurrentPlayerName: n }));
    };
})();
