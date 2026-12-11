# Changelog

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

Update: modules

## [v0.3.0] - 2026-12-02 Wed

Add [#26]: AviList.
Add: Open Tree of Life Taxonomy (OTT).
Add: Brazilian Flora and Fauna.
Add: Mammal Diversity Database.
Add: WoRMS.
Add: IUCN.
Add: generic Catalogue of Life ChecklistBank (CLB) source, CLB registry,
  WSC example.
Add: cache tokens, always keep source in sources dir.
Change: -d and -v flags refactored to be dry.
Change: update sflib, sfga; InferBasionyms in interface.
Change: remove sf dependency from CLB, remove CLB options.
Change: update modules.
Fix: keep issued date provided by a source unless -d flag is given.
Fix: Arctos duplicates.
Fix: go.sum.

## [v0.2.2] - 2026-03-14 Sat

Add [#25]: WCVP.
Add [#17]: IPNI.
Add [#24]: NZOR.
Add [#23]: MycoBank.
Add [#22]: Arctos.
Add [#21]: LPSN.
Fix: remove replace sflib from go.mod

## [v0.2.1] - 2026-03-05 Thu

Add: documentation in README.md, .zenodo.json.

## [v0.2.0] - 2026-02-19 Thu

Add: update modules.
Add: opton to infer basionyms in ITIS.
Add: ITIS.
Add [#19]: NCBI.
Add [#18]: Wikispecies.
Add [#16]: World Ferns, World Plants.
Add [#15]: IOC World Bird List.
Add: IDs to paleobiodb hierarchy.

## [v0.1.0] - 2025-02-12 Wed

Add [#12]: import Paleobiodb.
Add: update go-pretty to v6.
Add [#14]: verbose option to list.
Add: refactoring.
Add [#11]: import GRIN.
Add [#10]: support csv/tsv/psv import.
Add [#9]: text import.
Add: remove replace from go.mod, small refactoring.
Add: use iterator for ion names.
Add [#8]: import ION.
Add [#7]: generate sfga file.
Add [#6]: metadata from itis to sfga.
Add [#3,#4]: download and expand itis.
Add [#2]: list command.
Add [#1]: application skeleton.

## [v0.0.0] - 2024-06-13 Thu

Add: initial commit

## Footnotes

This document follows [changelog guidelines]

[v0.3.0]: https://github.com/sfborg/harvester/tree/v0.2.2...v0.3.0
[v0.2.2]: https://github.com/sfborg/harvester/tree/v0.2.1...v0.2.2
[v0.2.1]: https://github.com/sfborg/harverster/tree/v0.2.0...v0.2.1
[v0.2.0]: https://github.com/sfborg/harverster/tree/v0.1.0...v0.2.0
[v0.1.0]: https://github.com/sfborg/harverster/tree/v0.0.0...v0.1.0
[v0.0.0]: https://github.com/sfborg/harverster/tree/v0.0.0
[#26]: https://github.com/sfborg/harvester/issues/26
[#25]: https://github.com/sfborg/harvester/issues/25
[#24]: https://github.com/sfborg/harvester/issues/24
[#23]: https://github.com/sfborg/harvester/issues/23
[#22]: https://github.com/sfborg/harvester/issues/22
[#21]: https://github.com/sfborg/harvester/issues/21
[#20]: https://github.com/sfborg/harverster/issues/20
[#19]: https://github.com/sfborg/harverster/issues/19
[#18]: https://github.com/sfborg/harverster/issues/18
[#17]: https://github.com/sfborg/harverster/issues/17
[#16]: https://github.com/sfborg/harverster/issues/16
[#15]: https://github.com/sfborg/harverster/issues/15
[#14]: https://github.com/sfborg/harverster/issues/14
[#13]: https://github.com/sfborg/harverster/issues/13
[#12]: https://github.com/sfborg/harverster/issues/12
[#11]: https://github.com/sfborg/harverster/issues/11
[#10]: https://github.com/sfborg/harverster/issues/10
[#9]: https://github.com/sfborg/harverster/issues/9
[#8]: https://github.com/sfborg/harverster/issues/8
[#7]: https://github.com/sfborg/harverster/issues/7
[#6]: https://github.com/sfborg/harverster/issues/6
[#5]: https://github.com/sfborg/harverster/issues/5
[#4]: https://github.com/sfborg/harverster/issues/4
[#3]: https://github.com/sfborg/harverster/issues/3
[#2]: https://github.com/sfborg/harverster/issues/2
[#1]: https://github.com/sfborg/harverster/issues/1
[changelog guidelines]: https://keepachangelog.com/en/1.0.0/
