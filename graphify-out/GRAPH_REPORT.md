# Graph Report - opendocs  (2026-12-26)

## Corpus Check
- 333 files · ~271,926 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 11 file(s) not represented in the graph (top: (none) 8, .manifest 1, .xg 1)

## Summary
- 3002 nodes · 9562 edges · 144 communities (109 shown, 35 thin omitted)
- Extraction: 79% EXTRACTED · 21% INFERRED · 0% AMBIGUOUS · INFERRED: 2032 edges (avg confidence: 0.86)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `2750c27c`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- testing.T
- ui
- github.com/elaous/xango.Node
- go_pkg_strings
- extras.go
- a11yUI
- Client
- SealedVault
- publicUI
- scriptsPanel
- Host for stage 2
- steps
- panel_js.go
- e2e_images_test.go
- github.com/elaous/gojiberry/canvas.TextFlow
- go_pkg_time
- turnOn
- with
- e2e_ghost_test.go
- State
- State
- attacks_test.go
- Owner
- steps
- OpenDocs commercial licence
- T
- T
- transaction_owners_test.go
- v0.1.0 - 2026-12-20
- searchkeep.go
- UI
- Prefs
- Library
- context.Context
- newSearchRig
- e2e_privacy_test.go
- zine_test.go
- readaloud_js.go
- searchkeep_test.go
- flowDoc
- privacyUI
- steps
- DirError
- spellPanel
- syscall/js.Value
- github.com/elaous/gojiberry/docstore.Adapter
- opendocs/main.go
- addons.go
- github.com/elaous/gojiberry/e2etest.Tab
- .Speak
- attributes
- prefsUI
- deploy
- anchored
- collabUI
- mapform_test.go
- Store
- body
- .golangci.yml
- locks.go
- prefsdata_test.go
- a11yRuns
- pr.yml
- steps
- scope.go
- State
- Development setup
- Plan
- 11. Language tab (`langUI`)
- e2e_a11y_test.go
- Root own-work files
- headers_env_test.go
- graphify usage rules
- ParseKeyList
- sync.Mutex
- NewRecoveryKey
- useLocale
- readerSet
- openSearchDB
- Architecture
- targeted-tests.sh
- publicOffer
- Whole-repository review, 2026-12-20
- console.go
- e2e.yml
- experimental
- updates
- with
- queue.go
- imagesUI
- importMarkdown
- with
- Findings
- contact_links
- e2e_access_test.go
- Dir
- lint
- targeted-tests
- e2e-report.py
- github.com/elaous/gojiberry/canvas.TextFlow
- Private vulnerability reporting
- End-to-end tests
- NoRoomError
- Formats and fidelity
- Design: a Content Security Policy without `'unsafe-inline'` (PLAN.md Phase 5.2)
- Community Impact Guidelines
- Commercial licence page
- github.com/elaous/opendocs
- Build and run targets
- OpenDocs README
- env
- Vulnerability report contents
- Supported versions
- run
- webSpeechEngine
- What moves together
- files-worker.js
- features.md
- wasm_exec.js (Go project)
- people_test.go
- e2e_configsync_test.go
- scan.go
- 40-opendocs-headers.sh
- e2e
- Release checklist
- Transparency manifest
- ShownError
- boot.js
- .watchPanel
- tests
- cache
- endpoint.go
- split-ui-feature/scripts/check.sh
- add-zine-layout/scripts/check.sh
- extract-package/scripts/check.sh
- extract-package/SKILL.md
- merge-pr/scripts/check.sh
- merge-pr/SKILL.md
- measure.sh
- gojiberry-docs.md
- chromium.sh
- cover.sh

## God Nodes (most connected - your core abstractions)
1. `T()` - 248 edges
2. `ui` - 152 edges
3. `main()` - 100 edges
4. `Store` - 91 edges
5. `UI` - 80 edges
6. `Dir` - 65 edges
7. `Owner` - 49 edges
8. `State` - 48 edges
9. `recovery()` - 37 edges
10. `formsUI` - 36 edges

## Surprising Connections (you probably didn't know these)
- `Packages` --references--> `PanelHost`  [INFERRED]
  docs/architecture.md → internal/enc/panel_js.go
- ``ui` bridges 34 communities` --references--> `ui`  [INFERRED]
  docs/plans/graph-findings.md → cmd/opendocs/main.go
- `Phase 6: Split the `ui` struct by feature` --references--> `ui`  [INFERRED]
  PLAN.md → cmd/opendocs/main.go
- `Steps` --references--> `ui`  [INFERRED]
  PLAN.md → cmd/opendocs/main.go
- `2. Images` --references--> `mapHolder`  [INFERRED]
  docs/ui-split.md → cmd/opendocs/map.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **graphify usage rules** — claude_graphify_rules, claude_graphify_graph_json, claude_graphify_cli, claude_graphify_wiki_index, claude_graphify_report [EXTRACTED 1.00]
- **Dual licence framework** — commercial_agpl_v3, commercial_licence, contributing_licence_of_contributions, readme_licence, third_party_notices_inventory [INFERRED 0.85]
- **Pull request quality gate** — _github_pull_request_template_checklist, _github_pull_request_template_make_vet_test, _github_pull_request_template_make_lint, _github_pull_request_template_make_generate, contributing_pr_rules [INFERRED 0.85]

## Communities (144 total, 35 thin omitted)

### Community 0 - "testing.T"
Cohesion: 0.02
Nodes (135): TestWatchMyAddress(), The about page, Turning the site on, TestAboutTabShowsTheCreditAndTheSourceLink(), TestAboutPageHasNoAccessibilityViolationsAxe(), TestDialogFocusIsTrappedAndReturned(), TestMenuEntryChosenWithTheKeyboard(), TestMenusAreOperatedWithTheArrowKeys() (+127 more)

### Community 1 - "ui"
Cohesion: 0.04
Nodes (53): Split one feature off `ui`, syncComboboxAttrs(), documentLanguageMenu(), languageMenu(), pageEndpoint(), selectionLanguageMenu(), findPanel(), rememberTarget() (+45 more)

### Community 2 - "github.com/elaous/xango.Node"
Cohesion: 0.11
Nodes (28): aboutLink(), aboutPanel(), OwnerPubFingerprint(), checkStyle(), addRepositoryForm(), catalogueList(), deviceVoices(), hostOf() (+20 more)

### Community 4 - "extras.go"
Cohesion: 0.10
Nodes (7): drawDiagram(), validSVG(), scrubToken(), TestWithoutQueryParam(), WithoutQueryParam(), formsHolder, formsState

### Community 5 - "a11yUI"
Cohesion: 0.16
Nodes (12): mirrorComments(), a11yObjects(), newA11yUI(), 3. Speech, 8. Reading copy (`a11yUI`), OrderByPosition(), TestFloatingObjectsAreReadWhereTheyAre(), a11yDeps (+4 more)

### Community 6 - "Client"
Cohesion: 0.10
Nodes (15): Alert, AlertKind, Client, enrollmentOf(), failure(), OwnerFingerprint(), TestDirectoryClientAgainstTheDemoServer(), TestOwnerKeyEnrollmentAndSignedPublish() (+7 more)

### Community 7 - "SealedVault"
Cohesion: 0.17
Nodes (15): getSealed(), KeepCorrections(), KeepSpeech(), keptSpeechEntry(), LoadCorrections(), LoadSpeech(), putSealed(), SealKey() (+7 more)

### Community 8 - "publicUI"
Cohesion: 0.20
Nodes (4): decodePublic(), publicStore(), setNoindex(), publicUI

### Community 9 - "scriptsPanel"
Cohesion: 0.13
Nodes (12): formatToolbar(), resetBinding(), titleOf(), builtinCommands(), insertAtCaret(), runScript(), scriptsPanel(), stopScript() (+4 more)

### Community 10 - "Host for stage 2"
Cohesion: 0.17
Nodes (8): loadFormKey(), ImportOwnerKey(), Host for stage 2, WebKey, openOwnerDB(), webOwnerImport(), WebOwnerLoad(), WebOwnerSave()

### Community 11 - "steps"
Cohesion: 0.25
Nodes (8): steps, continue-on-error, id, if, name, run, shell, uses

### Community 12 - "panel_js.go"
Cohesion: 0.16
Nodes (5): signerFingerprint(), Options, UnreadableError, EraseWordMatches(), TestEraseWordIsExact()

### Community 13 - "e2e_images_test.go"
Cohesion: 0.13
Nodes (16): TestAddonsTabAndDictationOnTheDevice(), TestDraftDescriptionFromTheDescribeAddon(), TestDrawADiagramWithTheDiagramAddon(), TestLanguageTabWithTheLlmAddon(), TestReadTheTextInAPictureWithTheOcrAddon(), TestSpellingWithTheSpellAddonsDictionary(), TestTranslateTheSelectionWithTheTranslateAddon(), pngBytes() (+8 more)

### Community 14 - "github.com/elaous/gojiberry/canvas.TextFlow"
Cohesion: 0.11
Nodes (9): sealNote(), sealProps(), formFieldOffset(), formKindLabel(), formProblemText(), tableOfField(), Event(), TestEventHoldsTheShapeAlone() (+1 more)

### Community 15 - "go_pkg_time"
Cohesion: 0.07
Nodes (5): configExtra, fontDraft, packError, sendError, shareIncoming

### Community 16 - "turnOn"
Cohesion: 0.08
Nodes (57): Tests per pull request, docsText(), editConfig(), lockWhileLanguageRequestRuns(), reloadToSave(), TestAConfigWithItsSealsStrippedIsRefusedAtUnlock(), TestADeletedOrCorruptConfigIsNotEncryptionOff(), TestAForgedJournalIsRefusedInThePage() (+49 more)

### Community 17 - "with"
Cohesion: 0.07
Nodes (35): name, permissions, runs-on, steps, timeout-minutes, concurrency, cancel-in-progress, group (+27 more)

### Community 18 - "e2e_ghost_test.go"
Cohesion: 0.10
Nodes (28): ghostText(), openGhost(), TestGhostTextEscapeAndEnter(), TestGhostTextInTheMiddleOfALine(), TestGhostTextIsAcceptedByTabAlone(), TestGhostTextIsAnnouncedPolitely(), TestGhostTextIsOffByDefault(), TestFloatingNoteIsReadWhereItIsOnTheSheet() (+20 more)

### Community 19 - "State"
Cohesion: 0.09
Nodes (15): loadBucket(), CheckDue(), TestCheckDue(), lastUsedHere(), lifeLabel(), newLinks(), personLifeLabel(), personLifeOptions() (+7 more)

### Community 20 - "State"
Cohesion: 0.05
Nodes (16): Callbacks, State, readTime(), statsPanel(), statsState(), statusBar(), themePanel(), Doc() (+8 more)

### Community 21 - "attacks_test.go"
Cohesion: 0.19
Nodes (26): anchoredRig(), linkBy(), TestAConfigWithoutSealsIsRefusedWhateverItsVersion(), TestAForgedJournalCannotRekeyTheStoreToAnAttacker(), TestAJournalOnTheRealListSignedByAStrangerIsNotFinished(), TestAnEnableJournalOverAStoreWithOwnersIsRefused(), TestAnOlderValidConfigPutBackIsRefused(), TestAnOldLinkIsNotReplayedAsAJournalOverALaterCopyOfTheList() (+18 more)

### Community 22 - "Owner"
Cohesion: 0.10
Nodes (32): ownersHash(), signersOf(), bindingFor(), hasOwnerKey(), hasSigner(), journalLink(), linkMessage(), linkMessageN() (+24 more)

### Community 23 - "steps"
Cohesion: 0.06
Nodes (30): concurrency, cancel-in-progress, group, GOARCH, GOOS, name, runs-on, steps (+22 more)

### Community 24 - "OpenDocs commercial licence"
Cohesion: 0.09
Nodes (30): Contributor Covenant 2.1, Contributor Covenant Code of Conduct, GNU AGPL v3, OpenDocs commercial licence, LICENSE file, NOTICE file, Commercial licence request via issue, Before you start (+22 more)

### Community 25 - "T"
Cohesion: 0.15
Nodes (13): hintColour(), hintPhrase(), imposeNote(), publicPanel(), sideCaption(), zineOptions(), zinePreview(), zoomLabel() (+5 more)

### Community 26 - "T"
Cohesion: 0.07
Nodes (18): pageBase(), setLocale(), newSpeechUI(), Order, Packages, Risks, Splitting cmd/opendocs: boundary map, The blocker: shared helpers live in feature files (+10 more)

### Community 27 - "transaction_owners_test.go"
Cohesion: 0.08
Nodes (59): TestHooksNameTheUnlockingKeyAndReportProgress(), TestRemovingTheKeyThatSignedTheIndexSignsItAgain(), TestRestoreRebuildsTheConfigFromAKeyThatOpensTheFiles(), TestRoomIsCountedInStorageUnitsWithAMargin(), NewPasskeyKey(), NewRecoveryKey(), NewSSHKey(), doc() (+51 more)

### Community 28 - "v0.1.0 - 2026-12-20"
Cohesion: 0.27
Nodes (9): exportGate(), fixLabel(), floatingObjects(), newCheckUI(), operatorGateFloor(), 7. Check tab and gated export (`checkUI`), checkDeps, checkState (+1 more)

### Community 29 - "searchkeep.go"
Cohesion: 0.28
Nodes (10): deltaName(), dropDeltas(), keepChange(), keepIndex(), keyTag(), openKept(), SearchKey(), TestSearchKeyIsPerPlaceAndSecret() (+2 more)

### Community 30 - "UI"
Cohesion: 0.06
Nodes (9): UI, FirstUseError, Explain(), TestExplainAppendsTheCauseOfAFailedRollback(), TestExplainFillsTheNumbers(), TestExplainPassesOthersAndHandledThrough(), ownerList(), recipientRows() (+1 more)

### Community 31 - "Prefs"
Cohesion: 0.38
Nodes (7): applyPrefs(), historySteps(), loadPrefs(), lowMemory(), rootAttrs(), speechRate(), Prefs

### Community 32 - "Library"
Cohesion: 0.16
Nodes (10): item(), newLibrary(), TestConfigIsMadeAgainWhenTheServerChanges(), TestItemNames(), TestSavedThemesComeFromTheDeviceCopy(), TestStateStartsOffAndKeepsTheDefaultSet(), TestThemeTravelsWithTheDocument(), Host (+2 more)

### Community 33 - "context.Context"
Cohesion: 0.07
Nodes (10): Host, faultyRaw, front, origFile, readOnly, recorder, Of(), lapseAdapter (+2 more)

### Community 34 - "newSearchRig"
Cohesion: 0.17
Nodes (18): keysOf(), newSearchRig(), plan(), TestReplaceAcrossDocumentsKeepsTheOldTextAsAVersion(), TestReplaceAndUndoNeverOverwriteALaterSave(), ApplyReplace(), TestApplyReplaceLeavesUnplannedAndUnknownKeysAsConflicts(), TestApplyReplaceStopsWhenCancelled() (+10 more)

### Community 35 - "e2e_privacy_test.go"
Cohesion: 0.15
Nodes (15): cors(), TestLanguageTab(), TestOpenAShareLinkFromTheAddress(), TestLocalLogShowsAndExportsWhatWasSent(), TestPrivacySettingsAreInThePreferencesMenu(), TestSamplingKeepsAVisitOutAndSaysSo(), confirmServer(), newTelemetrySite() (+7 more)

### Community 36 - "zine_test.go"
Cohesion: 0.05
Nodes (77): Add a zine layout, main(), evenFields(), firstFields(), printPanel(), exportImposed(), TestAMiniZineExportsAsAnImposedPDF(), TestAPerfectBoundBookExportsAsAnImposedPDF() (+69 more)

### Community 37 - "readaloud_js.go"
Cohesion: 0.22
Nodes (14): networkVoices(), pauseReading(), ReadBar(), readerMenu(), ReadMenu(), skipReading(), stopReading(), voiceMenu() (+6 more)

### Community 38 - "searchkeep_test.go"
Cohesion: 0.28
Nodes (11): keptName(), newVault(), refresh(), TestKeptIndexIsSealedAndATamperedOrForeignOneIsRebuilt(), TestKeptIndexMeansOnlyChangedDocumentsAreRead(), testKey(), TestManyChangesAreFoldedIntoANewBase(), TestNoKeyMeansNothingIsKeptOrKeptIndexServed() (+3 more)

### Community 40 - "privacyUI"
Cohesion: 0.16
Nodes (7): browserFamily(), dntOn(), newPrivacy(), sampleLabel(), tabValue(), formsDeps, privacyUI

### Community 41 - "steps"
Cohesion: 0.10
Nodes (20): name, runs-on, steps, timeout-minutes, jobs, full-tests, name, on (+12 more)

### Community 42 - "DirError"
Cohesion: 0.18
Nodes (9): keepFormKey(), ExportOwnerKey(), GenerateOwnerKey(), TestOwnerMarksOfOtherPeoplesRows(), TestWatchNamesAResetOfTheOwnerKey(), DirError(), TestDirErrorNamesTheDirectoryFailures(), SignerFor() (+1 more)

### Community 43 - "spellPanel"
Cohesion: 0.13
Nodes (5): loadCustomWords(), saveCustomWords(), spellPanel(), findState, spellState

### Community 44 - "syscall/js.Value"
Cohesion: 0.05
Nodes (40): domPosition(), mirrorPosition(), mirrorRoot(), newWrittenPoint(), streamRunes(), streamToDOM(), dwellMillis(), scanMillis() (+32 more)

### Community 45 - "github.com/elaous/gojiberry/docstore.Adapter"
Cohesion: 0.13
Nodes (16): HasEncryptedFiles(), Inspect(), ReadOnly(), TestAMissingOrCorruptConfigOverEncryptedFilesIsNotEncryptionOff(), bare, Config, cloneConfig(), New() (+8 more)

### Community 46 - "opendocs/main.go"
Cohesion: 0.13
Nodes (3): filesReply, CallFiles(), startFilesWorker()

### Community 47 - "addons.go"
Cohesion: 0.15
Nodes (13): a(), addonInstall(), addonLabel(), addonModels(), addonRemove(), nonEmpty(), newAddonsUI(), askSpellAddon() (+5 more)

### Community 48 - "github.com/elaous/gojiberry/e2etest.Tab"
Cohesion: 0.13
Nodes (19): resetFolder(), TestAFolderWhosePermissionLapsedNeedsAClick(), TestAFolderWhosePermissionLapsesDuringTheSession(), TestSavingToAChosenFolder(), submitSteps(), submitSteps(), tabUntil(), TestEveryMenuEntryIsReachableByKeyboard() (+11 more)

### Community 49 - ".Speak"
Cohesion: 0.20
Nodes (7): pickVoice(), onOff(), runeIndexAt(), TestOnOff(), TestRuneIndexAtFindsTheRuneHoldingAUnit(), TestUTF16IndexCountsSurrogatePairs(), utf16Index()

### Community 50 - "attributes"
Cohesion: 0.13
Nodes (14): description, label, options, render, value, body, attributes, id (+6 more)

### Community 51 - "prefsUI"
Cohesion: 0.10
Nodes (14): fontItem(), pickFile(), prefsSyncOn(), pickPrefsFile(), setPrefs(), newPrefsUI(), onOff(), prefGroups() (+6 more)

### Community 52 - "deploy"
Cohesion: 0.07
Nodes (28): concurrency, cancel-in-progress, group, environment, name, runs-on, steps, timeout-minutes (+20 more)

### Community 54 - "collabUI"
Cohesion: 0.13
Nodes (13): authorOrSomeone(), commentSignature(), newCollabUI(), livePresence(), 10. Collaboration notices (`collabUI`), Addendum: the second set, How the groups were found, Open questions for approval (+5 more)

### Community 55 - "mapform_test.go"
Cohesion: 0.18
Nodes (12): Config(), AddressOK(), clients(), find(), hasAttr(), host(), TestAddressOK(), TestClientsAreKeptUntilTheAddressesChange() (+4 more)

### Community 56 - "Store"
Cohesion: 0.09
Nodes (8): TestAStaleTabCannotOverwriteKeyChangesMadeInAnother(), change, sameConfig(), NewKey, Store, checkNew(), recoverable(), storedUnits()

### Community 57 - "body"
Cohesion: 0.17
Nodes (11): description, label, body, attributes, id, type, validations, description (+3 more)

### Community 58 - ".golangci.yml"
Cohesion: 0.17
Nodes (11): exclude-functions, formatters, enable, linters, default, enable, settings, run (+3 more)

### Community 59 - "locks.go"
Cohesion: 0.16
Nodes (10): documentEquations(), elementsSections(), equationKey(), fieldKey(), imageKey(), objectKeys(), tableKey(), tableStylesPanel() (+2 more)

### Community 60 - "prefsdata_test.go"
Cohesion: 0.31
Nodes (9): ParsePrefs(), TestDwellAndScanSettingsKeepOnlyTheirKnownSteps(), TestEncodedPrefsReadBackTheSame(), TestParsePrefsColourBlindSafeColours(), TestParsePrefsKeepsWhatIsKnownAndDropsTheRest(), TestParsePrefsLanguageThemeAndAutoClose(), TestParsePrefsRefusesWhatIsNotAPreferencesFile(), TestTextScaleFollowsTheTextSizeSetting() (+1 more)

### Community 62 - "pr.yml"
Cohesion: 0.13
Nodes (14): name, runs-on, timeout-minutes, concurrency, cancel-in-progress, group, jobs, browser-smoke (+6 more)

### Community 63 - "steps"
Cohesion: 0.29
Nodes (12): steps, BASE, GOARCH, GOOS, steps, env, id, if (+4 more)

### Community 64 - "scope.go"
Cohesion: 0.09
Nodes (32): pageDoc(), shareParams(), lastTarget(), newFolderUI(), newShareUI(), 9. Share link and server target (`shareUI`), encSealedHint(), recoveryCheckDue() (+24 more)

### Community 65 - "State"
Cohesion: 0.11
Nodes (9): downloadChoices(), State, fidelityReport(), TestFidelityStateChoosesAFormatOnOfferAndReportsIt(), TestImportReportIsKeptWithTheDocument(), Exporters(), Register(), exporter (+1 more)

### Community 66 - "Development setup"
Cohesion: 0.27
Nodes (10): Pull request checklist, make generate, make lint, make vet test, Code comment rules, Development setup, make generate, make lint (+2 more)

### Community 67 - "Plan"
Cohesion: 0.13
Nodes (14): 7.0 Decisions, Context for a new session, Findings behind this plan, For every pull request, Order and dependencies, Phase 0: Decide scope, Phase 2: Documentation, Phase 3: Split `cmd/opendocs` (+6 more)

### Community 68 - "11. Language tab (`langUI`)"
Cohesion: 0.15
Nodes (11): newLangUI(), generate(), llmAddon(), pairModel(), translateAddon(), 11. Language tab (`langUI`), langDeps, langState (+3 more)

### Community 69 - "e2e_a11y_test.go"
Cohesion: 0.22
Nodes (9): itoa(), TestAccessibilityAndTranslation(), TestCheckTabListsFindingsAndGoesToThem(), TestDocumentLanguageIsInTheReadingCopyAndTheExport(), TestExportGate(), TestFontSelectorKeyboard(), TestImageDescriptionIsInTheReadingCopy(), TestScreenReaderCopyFollowsStructure() (+1 more)

### Community 71 - "headers_env_test.go"
Cohesion: 0.08
Nodes (30): TestNetworkVoicesAreChosenOnlyOnPurpose(), TestReadingAloudMarksTheSentenceAndTheWord(), TestTheReaderVoiceIsChosenByAccentAndGender(), TestMain(), Parse(), TestEveryLocationOfNginxConfCarriesAPolicy(), TestMatchFollowsNginxPrecedence(), TestParseReadsHeadersAndSkipsComments() (+22 more)

### Community 72 - "graphify usage rules"
Cohesion: 0.28
Nodes (9): graphify skill (.claude), graphify knowledge graph, graphify CLI lookup commands, graphify-out/graph.json, graphify query, path and explain, graphify-out/GRAPH_REPORT.md, graphify usage rules, graphify update command (+1 more)

### Community 73 - "ParseKeyList"
Cohesion: 0.18
Nodes (7): ListFingerprint(), TestListFingerprintGroupsTheDigest(), KeyListCode(), ParseKeyList(), keyListEnvelope, TestKeyListMovesToAnotherDevice(), TestParseKeyListRefusesWhatIsNotOne()

### Community 75 - "NewRecoveryKey"
Cohesion: 0.28
Nodes (9): printRecoverySheet(), RecoveryQR(), RecoveryFingerprint(), RecoverySheet(), gridOf(), TestRecoveryQRDrawsTheCodeOfTheKeyAndNothingElse(), TestRecoverySheetHasTheQRCodeOnlyWhenAsked(), TestRecoverySheetHoldsTheKeyAsPlainEscapedText() (+1 more)

### Community 76 - "useLocale"
Cohesion: 0.31
Nodes (8): initLocale(), fetchLangPack(), langCodes(), useLocale(), Catalog(), SetLocale(), TestSetLocaleChangesWhatLocaleReads(), TestTAndTnFollowTheLocale()

### Community 77 - "readerSet"
Cohesion: 0.24
Nodes (6): newReader(), publishRead(), readErrorWords(), showRead(), startReading(), readerSet

### Community 78 - "openSearchDB"
Cohesion: 0.50
Nodes (4): DeviceSecret(), openSearchDB(), recoverTo(), IDBVault

### Community 79 - "Architecture"
Cohesion: 0.33
Nodes (5): Architecture, Packages, Serving, Storage and encryption, Two WebAssembly programs

### Community 80 - "targeted-tests.sh"
Cohesion: 0.32
Nodes (6): Continuous integration, Build-tag sets, Test targets, full_run(), targeted-tests.sh script, vet_e2e()

### Community 81 - "publicOffer"
Cohesion: 0.40
Nodes (3): fragmentOf(), publicOffer(), TestPublicLinkPublishesAndTheLinksOpen()

### Community 82 - "Whole-repository review, 2026-12-20"
Cohesion: 0.50
Nodes (3): Checked, nothing found, Findings recorded, not fixed in Phase 7, Whole-repository review, 2026-12-20

### Community 85 - "e2e.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, jobs, name, permissions, contents, issues

### Community 86 - "experimental"
Cohesion: 0.22
Nodes (9): default, description, type, experimental, on, schedule, workflow_dispatch, cron (+1 more)

### Community 87 - "updates"
Cohesion: 0.29
Nodes (6): interval, updates, directory, package-ecosystem, schedule, version

### Community 88 - "with"
Cohesion: 0.29
Nodes (7): with, args, check-latest, fetch-depth, go-version, persist-credentials, version

### Community 89 - "queue.go"
Cohesion: 0.18
Nodes (8): hubURL(), keepToken(), keptToken(), liveProps(), tokenKey(), newLocalQueue(), Not extracted, localQueue

### Community 90 - "imagesUI"
Cohesion: 0.09
Nodes (22): installedModel(), diagramEditControl(), diagramReset(), editDiagram(), describeAddon(), draftNote(), hintOn(), documentImages() (+14 more)

### Community 91 - "importMarkdown"
Cohesion: 0.11
Nodes (18): importMarkdown(), runCheck(), TestCheckTabFindsTableHeadersAndTypedLists(), TestCheckTabFixesAnEmptyHeading(), TestOperatorMinimumExportGate(), exportHTML(), TestAnInlineEquationStandsInItsSentence(), TestInsertAnEquationRequireItsAlternativeAndExportIt() (+10 more)

### Community 92 - "with"
Cohesion: 0.25
Nodes (8): with, check-latest, go-version, if-no-files-found, name, path, persist-credentials, retention-days

### Community 93 - "Findings"
Cohesion: 0.25
Nodes (7): Findings, Graph maintenance, Inferred edges on `T()` are correct, Knowledge graph findings and follow-up plan, Plan, `ui` bridges 34 communities, Weakly connected nodes are documentation

### Community 94 - "contact_links"
Cohesion: 0.33
Nodes (5): blank_issues_enabled, contact_links, about, name, url

### Community 96 - "e2e_access_test.go"
Cohesion: 0.52
Nodes (6): openWithPrefs(), TestDwellClickActivatesAControlTheRestingPointerIsOn(), TestDwellClickIsCancelledByMovingAway(), TestDwellClickIsOffUnlessAsked(), TestSwitchScanningHandsTheKeyboardToTheDocumentAndBack(), TestSwitchScanningLightsControlsAndSpaceChoosesOne()

### Community 98 - "Dir"
Cohesion: 0.10
Nodes (14): chosenServerStore(), Key, OwnerState, Findings to fix, Dir, dirMarks, ConfirmedServer(), NewDir() (+6 more)

### Community 99 - "lint"
Cohesion: 0.50
Nodes (4): lint, name, runs-on, timeout-minutes

### Community 100 - "targeted-tests"
Cohesion: 0.50
Nodes (4): targeted-tests, name, runs-on, timeout-minutes

### Community 105 - "github.com/elaous/gojiberry/canvas.TextFlow"
Cohesion: 0.08
Nodes (27): goToHeading(), diagramAddon(), diagramKindLabel(), diagramSection(), replaceDiagram(), selectedText(), convertToPNG(), outlineMover() (+19 more)

### Community 107 - "Private vulnerability reporting"
Cohesion: 0.67
Nodes (3): Code of Conduct enforcement reporting, Private vulnerability reporting, Seven-day acknowledgement target

### Community 108 - "End-to-end tests"
Cohesion: 0.67
Nodes (3): Browser tests, End-to-end tests, axe-core test-only dependency

### Community 110 - "Formats and fidelity"
Cohesion: 0.25
Nodes (7): Fidelity, Formats, Formats and fidelity, Preview, Print options, Tests, Zine layouts

### Community 111 - "Design: a Content Security Policy without `'unsafe-inline'` (PLAN.md Phase 5.2)"
Cohesion: 0.15
Nodes (12): 1. The Scripts sandbox, 2. Keeping hashes in sync, 3. Hosted voices and workers, 4. Browser test, 5. Pull requests, Decisions, Design: a Content Security Policy without `'unsafe-inline'` (PLAN.md Phase 5.2), Offline and navigation (+4 more)

### Community 118 - "env"
Cohesion: 0.40
Nodes (5): EXPERIMENTAL, GH_TOKEN, RUN_URL, TESTS, env

### Community 121 - "run"
Cohesion: 0.40
Nodes (5): run, default, description, options, type

### Community 122 - "webSpeechEngine"
Cohesion: 0.21
Nodes (4): speechAPI(), speechSupported(), webSpeech, webSpeechEngine

### Community 123 - "What moves together"
Cohesion: 0.10
Nodes (21): Changelog, Unreleased, v0.1.0 - 2026-12-20, newEncUI(), locationNodes(), newSearchAllUI(), Design: moving the directory, owner and panel code into `internal/enc`, Findings (+13 more)

### Community 133 - "people_test.go"
Cohesion: 0.36
Nodes (8): newState(), TestHandleCharsAreReplaced(), TestHandleOfUsesTheNameBeforeTheAt(), TestHandlesOfSharedNamesGetNumberedSuffixes(), TestHasIsCaseInsensitive(), TestLinkLifetimeFollowsTheChosenKey(), TestSnapshotCountsIncomingAndInUse(), TestUnknownAddressHasNoHandle()

### Community 134 - "e2e_configsync_test.go"
Cohesion: 0.42
Nodes (6): contains(), openOnSettingsServer(), settingsSite(), TestAFontOfMyOwnIsKeptAndUsable(), TestPreferencesFollowThePersonWhenAsked(), TestShareAThemeAsAFile()

### Community 135 - "scan.go"
Cohesion: 0.24
Nodes (4): isUI(), keys(), main(), fn

### Community 136 - "40-opendocs-headers.sh"
Cohesion: 0.67
Nodes (5): check_characters(), fail(), origin(), 40-opendocs-headers.sh script, written_here()

### Community 137 - "e2e"
Cohesion: 0.29
Nodes (7): env, name, runs-on, timeout-minutes, CHROMIUM, E2E_BROWSER_LOGS, e2e

### Community 138 - "Release checklist"
Cohesion: 0.40
Nodes (4): Checked before the release, Not done in the release pull request, Release checklist, Steps for the maintainer

### Community 139 - "Transparency manifest"
Cohesion: 0.33
Nodes (5): Keeping it current, Known gaps, Transparency manifest, What a manifest cannot say, What it lists

### Community 143 - ".watchPanel"
Cohesion: 0.17
Nodes (3): LogKeyFingerprint(), NormalizeFingerprint(), TestLogKeyFingerprintsAreComparable()

### Community 145 - "tests"
Cohesion: 0.50
Nodes (4): tests, default, description, type

## Knowledge Gaps
- **29 isolated node(s):** `github.com/elaous/opendocs`, `Code of Conduct enforcement reporting`, `Seven-day acknowledgement target`, `Browser tests`, `axe-core test-only dependency` (+24 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 498 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **35 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `T()` connect `T` to `testing.T`, `ui`, `github.com/elaous/xango.Node`, `extras.go`, `a11yUI`, `Client`, `SealedVault`, `publicUI`, `scriptsPanel`, `github.com/elaous/gojiberry/canvas.TextFlow`, `go_pkg_time`, `State`, `State`, `T`, `v0.1.0 - 2026-12-20`, `UI`, `Library`, `context.Context`, `zine_test.go`, `readaloud_js.go`, `privacyUI`, `DirError`, `syscall/js.Value`, `github.com/elaous/gojiberry/docstore.Adapter`, `addons.go`, `prefsUI`, `collabUI`, `locks.go`, `scope.go`, `State`, `11. Language tab (`langUI`)`, `useLocale`, `readerSet`, `imagesUI`, `Findings`, `Dir`, `github.com/elaous/gojiberry/canvas.TextFlow`, `What moves together`, `.watchPanel`?**
  _High betweenness centrality (0.107) - this node is a cross-community bridge._
- **Are the 136 inferred relationships involving `T()` (e.g. with `addonLabel()` and `diagramEditControl()`) actually correct?**
  _`T()` has 136 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/elaous/opendocs`, `Code of Conduct enforcement reporting`, `Seven-day acknowledgement target` to the rest of the system?**
  _29 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.017715858273133815 - nodes in this community are weakly interconnected._
- **Why does `ui` connect `ui` to `a11yUI`, `publicUI`, `scriptsPanel`, `github.com/elaous/gojiberry/canvas.TextFlow`, `State`, `State`, `T`, `T`, `v0.1.0 - 2026-12-20`, `Library`, `newSearchRig`, `zine_test.go`, `flowDoc`, `privacyUI`, `spellPanel`, `syscall/js.Value`, `opendocs/main.go`, `addons.go`, `prefsUI`, `collabUI`, `locks.go`, `scope.go`, `State`, `Plan`, `11. Language tab (`langUI`)`, `Whole-repository review, 2026-12-20`, `console.go`, `queue.go`, `imagesUI`, `Findings`, `github.com/elaous/gojiberry/canvas.TextFlow`, `What moves together`?**
  _High betweenness centrality (0.067) - this node is a cross-community bridge._
- **Are the 34 inferred relationships involving `ui` (e.g. with `v0.1.0 - 2026-12-20` and `Split one feature off `ui``) actually correct?**
  _`ui` has 34 INFERRED edges - model-reasoned connections that need verification._
- **Should `ui` be split into smaller, more focused modules?**
  _Cohesion score 0.04364035087719298 - nodes in this community are weakly interconnected._