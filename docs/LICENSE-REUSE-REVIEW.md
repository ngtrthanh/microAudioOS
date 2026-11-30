# License and reuse review — 2026-11-30

Preliminary 26-item review; version/file/dependency, EULA and redistribution audit pending. No product relaunch.

| # | Product | License / conditions | Reuse direction | Source |
|---:|---|---|---|---|
| 1 | Euphony / Stylus | Thương mại; OSS theo từng package | Thiết kế RAM-root, album cache, profile; chưa có quyền sao chép core | https://euphony-audio.com/v4/stylus/ |
| 2 | GentooPlayer | Thương mại; Gentoo và package OSS riêng | RamSystem, kernel tuning; lấy OSS từ upstream | https://gentooplayers.com/ |
| 3 | AudioLinux | Thương mại; Linux và công cụ OSS riêng | IRQ, CPU isolation, RT kernel; dùng công cụ upstream | https://www.audio-linux.com/ |
| 4 | Snakeoil OS | MIT theo disclaimer chính thức; kiểm tra LICENSE từng repo | Ưu tiên kiểm tra source, REST API, quản lý engine và resource policy | https://kb.snakeoil-os.net/books/2-install-update/page/software-disclaimer |
| 5 | Volumio | GPL theo từng repo; premium riêng | OS build, player integration, onboarding; kiểm tra copyleft | https://github.com/volumio |
| 6 | Daphile | Binary miễn phí; thành phần OSS có license riêng | Dùng đối chứng; lấy Squeezelite/Lyrion từ upstream | https://www.daphile.com/ |
| 7 | JPLAY FEMTO | Thương mại | Mô hình dual-PC, UPnP; tích hợp theo điều kiện | https://jplay.eu/manual/ |
| 8 | AudiophileOptimizer | Thương mại | Nghiên cứu system policy và recovery | https://www.highend-audiopc.com/audiophile-optimizer |
| 9 | Fidelizer Pro | Thương mại | Nghiên cứu profile có thể đảo ngược | https://fidelizer-audio.com/user-guide/ |
| 10 | Process Lasso | Thương mại | Nghiên cứu watchdog, adaptive scheduling | https://bitsum.com/apps/process-lasso/docs/rules/ |
| 11 | Innuos Sense | Độc quyền | Mô hình system modes và library UX | https://innuos.com/kb/system-modes-explained/ |
| 12 | Taiko XDMS | Độc quyền | Đối chiếu kiến trúc; nội bộ chưa xác minh | https://support.taikoaudio.com/knowledge/article/190 |
| 13 | Antipodes AMS | Độc quyền; engine OSS riêng | Multi-engine orchestration; engine từ upstream | https://antipodes.support/t/antipodes-audio-amsv5-release-information/1967 |
| 14 | Aurender Conductor | Độc quyền | Thiết kế cache phân tầng | https://aurender.com/home/a20/ |
| 15 | LUMIN | Độc quyền; chuẩn mở riêng | UPnP/OpenHome interoperability nếu hỗ trợ | https://www.luminmusic.com/support.html |
| 16 | Melco / DELA | Độc quyền; phần mềm bên thứ ba riêng | Metadata và topology dual Ethernet | https://minimserver.com/melco/ |
| 17 | Silent Angel VitOS | Binary; package OSS riêng | Đối chứng minimal endpoint theo điều kiện sử dụng | https://silentangel.com/app/ |
| 18 | RuneAudio / rAudio | RuneUI GPL; rAudio kiểm tra riêng | MPD integration, profile; kiểm tra maintenance và license | https://github.com/RuneAudio/RuneUI |
| 19 | Roon | Core/RAAT độc quyền; node-roon-api Apache-2.0 | Extension API; không bao gồm quyền phân phối Core/RAAT | https://github.com/RoonLabs/node-roon-api/blob/master/LICENSE |
| 20 | Audirvana | Thương mại | Thiết kế audio analysis, preload | https://audirvana.com/advanced-audio-features/ |
| 21 | HQPlayer / NAA | Thương mại; NAA binary riêng | Đối chứng endpoint; chưa xác minh quyền phân phối lại | https://signalyst.com/hqplayer-embedded/ |
| 22 | Diretta | SDK/protocol theo điều kiện riêng | Tích hợp có điều kiện; chưa xác minh quyền phân phối | https://www.diretta.link/ |
| 23 | piCorePlayer / Lyrion / Squeezelite | Nhiều license OSS; từng package riêng | RAM-root, boot, persistence; không buộc LMS hay UI pCP | https://docs.picoreplayer.org/components/picore/ |
| 24 | MPD / myMPD / myMPDos | MPD GPL-2.0-or-later; myMPD/myMPDos GPLv3; libmpdclient BSD | Daemon/API, queue, gapless, RAM-root; test DAC | https://github.com/MusicPlayerDaemon/MPD |
| 25 | moOde | GPLv3 theo repo | DAC discovery, ALSA, import/storage, renderer, DSP integration | https://github.com/moode-player/moode/blob/develop/LICENSE |
| 26 | Navidrome | GPLv3 theo repo | Music server riêng, metadata, OpenSubsonic | https://github.com/navidrome/navidrome |

Corrections: Snakeoil [MIT declaration](https://kb.snakeoil-os.net/books/2-install-update/page/software-disclaimer) and [build documentation](https://kb.snakeoil-os.net/books/1-developers-guide/page/building-snakeoil-os); scope not audited. CamillaDSP [GPL-3.0-only OR MPL-2.0](https://github.com/HEnquist/camilladsp/blob/master/Cargo.toml), [ASIO GPLv3-only](https://github.com/HEnquist/camilladsp/blob/master/README.md). Roon [API SDK Apache-2.0](https://github.com/RoonLabs/node-roon-api/blob/master/LICENSE) is not RAAT/Core. GPL independent process is not automatic exemption; review actual integration and distribution.

Adaptive Listening Experience is a research hypothesis: fidelity, perception, preference separately; digital integrity, analog measurement, controlled listening, distributed listening. Reuse existing player and library via adapters; no firmware work, new product announcement or claims of measured benefit. No numerical reuse estimates presented as verified facts.
