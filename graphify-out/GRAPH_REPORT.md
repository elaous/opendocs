# Graph Report - opendocs  (2026-12-26)

## Corpus Check
- 333 files · ~271,768 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 11 file(s) not represented in the graph (top: (none) 8, .manifest 1, .xg 1)

## Summary
- 3001 nodes · 9560 edges · 158 communities (123 shown, 35 thin omitted)
- Extraction: 79% EXTRACTED · 21% INFERRED · 0% AMBIGUOUS · INFERRED: 2032 edges (avg confidence: 0.86)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `6574fff0`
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
- .encPeople
- publicUI
- main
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
- e2e_encrypt_test.go
- T
- transaction_owners_test.go
- v0.1.0 - 2026-12-20
- Sides
- UI
- Prefs
- Library
- context.Context
- searchkeep_test.go
- e2e_privacy_test.go
- zine_test.go
- readaloud_js.go
- readpiper_js.go
- flowDoc
- privacyUI
- steps
- DirError
- spellPanel
- accessUI
- github.com/elaous/gojiberry/docstore.Adapter
- opendocs/main.go
- addons.go
- github.com/elaous/gojiberry/e2etest.Tab
- pushnotify.go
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
- folderUI
- Root own-work files
- headers_env_test.go
- graphify usage rules
- .run
- sync.Mutex
- NewRecoveryKey
- useLocale
- syscall/js.Value
- shareUI
- Arrange
- targeted-tests.sh
- publicOffer
- Key
- e2e_encrypt_attacks_test.go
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
- Directory
- e2e_access_test.go
- e2e_errors_test.go
- Dir
- lint
- targeted-tests
- NewKey
- e2e-report.py
- .prefsPanel
- e2e_zine_test.go
- .mediaSections
- playback
- Private vulnerability reporting
- End-to-end tests
- NoRoomError
- Formats and fidelity
- Design: a Content Security Policy without `'unsafe-inline'` (PLAN.md Phase 5.2)
- e2e_folder_test.go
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
- addonjs.go
- features.md
- wasm_exec.js (Go project)
- e2e_axe_test.go
- Register
- Layout
- people_test.go
- e2e_configsync_test.go
- scan.go
- 40-opendocs-headers.sh
- e2e
- Release checklist
- Transparency manifest
- configExtra
- ShownError
- boot.js
- .watchPanel
- researchState
- tests
- cache
- main_live.go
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
- `Phase 6: Split the `ui` struct by feature` --references--> `ui`  [INFERRED]
  PLAN.md → cmd/opendocs/main.go
- `Steps` --references--> `ui`  [INFERRED]
  PLAN.md → cmd/opendocs/main.go
- `2. Keeping hashes in sync` --references--> `RecoverySheet()`  [INFERRED]
  docs/csp.md → encstore/sheet.go
- `2. Images` --references--> `mapHolder`  [INFERRED]
  docs/ui-split.md → cmd/opendocs/map.go
- ``ui` bridges 34 communities` --references--> `ui`  [INFERRED]
  docs/plans/graph-findings.md → cmd/opendocs/main.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **graphify usage rules** — claude_graphify_rules, claude_graphify_graph_json, claude_graphify_cli, claude_graphify_wiki_index, claude_graphify_report [EXTRACTED 1.00]
- **Dual licence framework** — commercial_agpl_v3, commercial_licence, contributing_licence_of_contributions, readme_licence, third_party_notices_inventory [INFERRED 0.85]
- **Pull request quality gate** — _github_pull_request_template_checklist, _github_pull_request_template_make_vet_test, _github_pull_request_template_make_lint, _github_pull_request_template_make_generate, contributing_pr_rules [INFERRED 0.85]

## Communities (158 total, 35 thin omitted)

### Community 0 - "testing.T"
Cohesion: 0.02
Nodes (130): TestWatchMyAddress(), TestAboutTabShowsTheCreditAndTheSourceLink(), TestRightToLeftParagraphInTheEditor(), TestColumnCommands(), TestConsoleTabRunsCommandsOnTheDocuments(), TestCrashCodesAreSeparateAndScrubbed(), siteWithNginxHeaders(), TestOnlineScriptFrameKeepsTheSandboxAttributeAndAnOpaqueDestination() (+122 more)

### Community 1 - "ui"
Cohesion: 0.05
Nodes (42): Split one feature off `ui`, syncComboboxAttrs(), fileType(), newConsole(), elementsSections(), formsTab(), newFormsUI(), formsTab() (+34 more)

### Community 2 - "github.com/elaous/xango.Node"
Cohesion: 0.10
Nodes (30): aboutLink(), aboutPanel(), tocControls(), OwnerPubFingerprint(), checkStyle(), zoomLabel(), addRepositoryForm(), catalogueList() (+22 more)

### Community 3 - "go_pkg_strings"
Cohesion: 0.06
Nodes (8): TestFoldersAndBreadcrumb(), TestLinkAndDownload(), TestLazyLanguagesAndRightToLeft(), TestRightToLeftInterfacePassesAxe(), TestInsertAMapFromAPlusCodeAndFromAnAddress(), TestServiceWorkerKeepsTheAppForRepeatVisits(), TestDraggingATableGripResizesAColumnAndARow(), TestTableGripsSelectAndTheStylesTabActsOnThem()

### Community 5 - "a11yUI"
Cohesion: 0.19
Nodes (9): goToHeading(), a11yObjects(), newA11yUI(), 8. Reading copy (`a11yUI`), OrderByPosition(), TestFloatingObjectsAreReadWhereTheyAre(), a11yDeps, a11yUI (+1 more)

### Community 6 - "Client"
Cohesion: 0.15
Nodes (11): Client, enrollmentOf(), failure(), OwnerFingerprint(), TestDirectoryClientAgainstTheDemoServer(), TestOwnerKeyEnrollmentAndSignedPublish(), TestRequireOwnerReturnsTheRowsWithErrUnenrolled(), TestRotateAndResetTheOwnerKey() (+3 more)

### Community 7 - ".encPeople"
Cohesion: 0.12
Nodes (8): parseOwner(), parseOwners(), Explain(), TestExplainAppendsTheCauseOfAFailedRollback(), TestExplainFillsTheNumbers(), TestExplainPassesOthersAndHandledThrough(), parseRecipient(), recipientRows()

### Community 8 - "publicUI"
Cohesion: 0.17
Nodes (5): newPublic(), publicPanel(), publicStore(), setNoindex(), publicUI

### Community 9 - "main"
Cohesion: 0.06
Nodes (29): newCollabUI(), readTime(), selectedText(), statsPanel(), statsState(), rememberTarget(), formatToolbar(), livePresence() (+21 more)

### Community 10 - "Host for stage 2"
Cohesion: 0.18
Nodes (8): loadFormKey(), ImportOwnerKey(), Host for stage 2, WebKey, openOwnerDB(), webOwnerImport(), WebOwnerLoad(), WebOwnerSave()

### Community 11 - "steps"
Cohesion: 0.25
Nodes (8): steps, continue-on-error, id, if, name, run, shell, uses

### Community 12 - "panel_js.go"
Cohesion: 0.18
Nodes (3): signerFingerprint(), Options, UnreadableError

### Community 13 - "e2e_images_test.go"
Cohesion: 0.08
Nodes (25): itoa(), TestAccessibilityAndTranslation(), TestCheckTabListsFindingsAndGoesToThem(), TestDocumentLanguageIsInTheReadingCopyAndTheExport(), TestExportGate(), TestFontSelectorKeyboard(), TestImageDescriptionIsInTheReadingCopy(), TestScreenReaderCopyFollowsStructure() (+17 more)

### Community 14 - "github.com/elaous/gojiberry/canvas.TextFlow"
Cohesion: 0.08
Nodes (18): findPanel(), sealNote(), sealProps(), formFieldOffset(), formKindLabel(), formProblemText(), newFormsUI(), tableOfField() (+10 more)

### Community 16 - "turnOn"
Cohesion: 0.15
Nodes (30): Tests per pull request, TestLockClearsWhatWasTypedInThePicturesTab(), TestTheKeyDirectoryFromALinkIsNeverAppliedUnasked(), saveConfidential(), TestAChangedKeyListIsRefusedAtUnlock(), TestAClosedPasskeyPromptIsExplainedAndRetriedWithoutAnotherPasskey(), TestEraseTheEncryptedStore(), TestHiddenNamesAreDrawnTranslatedAndStoredInEnglish() (+22 more)

### Community 17 - "with"
Cohesion: 0.07
Nodes (35): name, permissions, runs-on, steps, timeout-minutes, concurrency, cancel-in-progress, group (+27 more)

### Community 18 - "e2e_ghost_test.go"
Cohesion: 0.11
Nodes (27): ghostText(), openGhost(), TestGhostTextEscapeAndEnter(), TestGhostTextInTheMiddleOfALine(), TestGhostTextIsAcceptedByTabAlone(), TestGhostTextIsAnnouncedPolitely(), TestGhostTextIsOffByDefault(), TestFloatingNoteIsReadWhereItIsOnTheSheet() (+19 more)

### Community 19 - "State"
Cohesion: 0.09
Nodes (15): CheckDue(), TestCheckDue(), lastUsedHere(), lifeLabel(), newLinks(), personLifeLabel(), personLifeOptions(), roleLabel() (+7 more)

### Community 20 - "State"
Cohesion: 0.05
Nodes (21): Callbacks, State, statusBar(), hubURL(), keepToken(), keptToken(), liveProps(), tokenKey() (+13 more)

### Community 21 - "attacks_test.go"
Cohesion: 0.20
Nodes (23): anchoredRig(), linkBy(), TestAConfigWithoutSealsIsRefusedWhateverItsVersion(), TestAForgedJournalCannotRekeyTheStoreToAnAttacker(), TestAJournalOnTheRealListSignedByAStrangerIsNotFinished(), TestAMissingOrCorruptConfigOverEncryptedFilesIsNotEncryptionOff(), TestAnEnableJournalOverAStoreWithOwnersIsRefused(), TestAnOlderValidConfigPutBackIsRefused() (+15 more)

### Community 22 - "Owner"
Cohesion: 0.19
Nodes (26): ownersHash(), bindingFor(), hasOwnerKey(), hasSigner(), journalLink(), linkMessage(), linkMessageN(), linkRecorded() (+18 more)

### Community 23 - "steps"
Cohesion: 0.06
Nodes (30): concurrency, cancel-in-progress, group, GOARCH, GOOS, name, runs-on, steps (+22 more)

### Community 24 - "OpenDocs commercial licence"
Cohesion: 0.09
Nodes (30): Contributor Covenant 2.1, Contributor Covenant Code of Conduct, GNU AGPL v3, OpenDocs commercial licence, LICENSE file, NOTICE file, Commercial licence request via issue, Before you start (+22 more)

### Community 25 - "e2e_encrypt_test.go"
Cohesion: 0.24
Nodes (9): TestADeletedOrCorruptConfigIsNotEncryptionOff(), TestAnInterruptedEnableIsFinishedAfterAReload(), TestAStorageQuotaFailureLeavesTheStoreAsItWas(), TestFirstSSHUnlockOnANewBrowserAsksForTheListFingerprint(), sshKeyPair(), storedText(), TestEncryptedStore(), TestEncryptedStorePasskeyNeedsASecondKey() (+1 more)

### Community 26 - "T"
Cohesion: 0.08
Nodes (26): pageBase(), setLocale(), hintColour(), hintPhrase(), evenFields(), firstFields(), imposeNote(), printPanel() (+18 more)

### Community 27 - "transaction_owners_test.go"
Cohesion: 0.07
Nodes (70): TestHooksNameTheUnlockingKeyAndReportProgress(), TestRemovingTheKeyThatSignedTheIndexSignsItAgain(), TestRestoreRebuildsTheConfigFromAKeyThatOpensTheFiles(), TestRoomIsCountedInStorageUnitsWithAMargin(), NewPasskeyKey(), NewSSHKey(), PublicOf(), doc() (+62 more)

### Community 28 - "v0.1.0 - 2026-12-20"
Cohesion: 0.23
Nodes (11): Changelog, Unreleased, v0.1.0 - 2026-12-20, exportGate(), fixLabel(), newCheckUI(), operatorGateFloor(), 7. Check tab and gated export (`checkUI`) (+3 more)

### Community 29 - "Sides"
Cohesion: 0.14
Nodes (23): Add a zine layout, spineEdge(), nested(), Padded(), Sheets(), Sides(), TestBookletSheetGrowsByTheBleedAndMarks(), TestMiniZineFoldsIntoOrder() (+15 more)

### Community 30 - "UI"
Cohesion: 0.10
Nodes (3): UI, FirstUseError, ownerList()

### Community 31 - "Prefs"
Cohesion: 0.26
Nodes (8): applyPrefs(), historySteps(), loadPrefs(), lowMemory(), rootAttrs(), setPrefs(), Prefs, readerSet

### Community 32 - "Library"
Cohesion: 0.16
Nodes (10): item(), newLibrary(), TestConfigIsMadeAgainWhenTheServerChanges(), TestItemNames(), TestSavedThemesComeFromTheDeviceCopy(), TestStateStartsOffAndKeepsTheDefaultSet(), TestThemeTravelsWithTheDocument(), Host (+2 more)

### Community 33 - "context.Context"
Cohesion: 0.08
Nodes (9): Host, faultyRaw, front, origFile, readOnly, recorder, lapseAdapter, serverClient (+1 more)

### Community 34 - "searchkeep_test.go"
Cohesion: 0.05
Nodes (60): newSearchAllUI(), DeviceSecret(), openSearchDB(), recoverTo(), deltaName(), dropDeltas(), keepChange(), keepIndex() (+52 more)

### Community 35 - "e2e_privacy_test.go"
Cohesion: 0.30
Nodes (11): TestLocalLogShowsAndExportsWhatWasSent(), TestPrivacySettingsAreInThePreferencesMenu(), TestSamplingKeepsAVisitOutAndSaysSo(), confirmServer(), newTelemetrySite(), openWithServer(), TestGlobalPrivacyControlKeepsItOff(), TestOptedOutSendsNoRequestAtAll() (+3 more)

### Community 36 - "zine_test.go"
Cohesion: 0.15
Nodes (22): main(), TestPrintOptionsGrowTheImposedSheet(), Format(), Handle(), themeBackground(), Impose(), pageSizes(), SheetSizes() (+14 more)

### Community 37 - "readaloud_js.go"
Cohesion: 0.18
Nodes (20): networkVoices(), newReader(), pauseReading(), publishRead(), ReadBar(), readerMenu(), readErrorWords(), ReadMenu() (+12 more)

### Community 38 - "readpiper_js.go"
Cohesion: 0.17
Nodes (6): From(), Of(), openVoiceCache(), voiceURL(), cacheStore, jsFetcher

### Community 40 - "privacyUI"
Cohesion: 0.17
Nodes (7): browserFamily(), dntOn(), loadBucket(), newPrivacy(), tabValue(), formsDeps, privacyUI

### Community 41 - "steps"
Cohesion: 0.10
Nodes (20): name, runs-on, steps, timeout-minutes, jobs, full-tests, name, on (+12 more)

### Community 42 - "DirError"
Cohesion: 0.16
Nodes (10): keepFormKey(), ExportOwnerKey(), GenerateOwnerKey(), TestOwnerMarksOfOtherPeoplesRows(), TestWatchNamesAResetOfTheOwnerKey(), ownerUI, DirError(), TestDirErrorNamesTheDirectoryFailures() (+2 more)

### Community 43 - "spellPanel"
Cohesion: 0.13
Nodes (6): dictionaryServer(), loadCustomWords(), saveCustomWords(), spellPanel(), findState, spellState

### Community 44 - "accessUI"
Cohesion: 0.29
Nodes (6): dwellMillis(), scanMillis(), scanName(), setAccess(), usable(), accessUI

### Community 45 - "github.com/elaous/gojiberry/docstore.Adapter"
Cohesion: 0.36
Nodes (6): HasEncryptedFiles(), Inspect(), bare, New(), newEncStore(), NewOff()

### Community 46 - "opendocs/main.go"
Cohesion: 0.08
Nodes (3): filesReply, CallFiles(), startFilesWorker()

### Community 47 - "addons.go"
Cohesion: 0.14
Nodes (13): a(), addonInstall(), addonLabel(), addonModels(), addonRemove(), nonEmpty(), newAddonsUI(), askSpellAddon() (+5 more)

### Community 48 - "github.com/elaous/gojiberry/e2etest.Tab"
Cohesion: 0.24
Nodes (11): submitSteps(), submitSteps(), checkLink(), newLink(), TestShareLinks(), indexLine(), sealedIndex(), searchFor() (+3 more)

### Community 49 - "pushnotify.go"
Cohesion: 0.39
Nodes (11): ensurePush(), pushFail(), pushPost(), pushRegistration(), pushResync(), pushSection(), pushServerOK(), pushSubscription() (+3 more)

### Community 50 - "attributes"
Cohesion: 0.13
Nodes (14): description, label, options, render, value, body, attributes, id (+6 more)

### Community 51 - "prefsUI"
Cohesion: 0.14
Nodes (7): fontItem(), pickFile(), prefsSyncOn(), newPrefsUI(), prefsDeps, prefsUI, storedFont

### Community 52 - "deploy"
Cohesion: 0.07
Nodes (28): concurrency, cancel-in-progress, group, environment, name, runs-on, steps, timeout-minutes (+20 more)

### Community 54 - "collabUI"
Cohesion: 0.16
Nodes (10): authorOrSomeone(), commentSignature(), 10. Collaboration notices (`collabUI`), Addendum: the second set, How the groups were found, Open questions for approval, TestWhatOthersChangedWhileOffline(), awayState (+2 more)

### Community 55 - "mapform_test.go"
Cohesion: 0.18
Nodes (12): Config(), AddressOK(), clients(), find(), hasAttr(), host(), TestAddressOK(), TestClientsAreKeptUntilTheAddressesChange() (+4 more)

### Community 56 - "Store"
Cohesion: 0.12
Nodes (4): TestAStaleTabCannotOverwriteKeyChangesMadeInAnother(), New(), sameConfig(), Store

### Community 57 - "body"
Cohesion: 0.17
Nodes (11): description, label, body, attributes, id, type, validations, description (+3 more)

### Community 58 - ".golangci.yml"
Cohesion: 0.17
Nodes (11): exclude-functions, formatters, enable, linters, default, enable, settings, run (+3 more)

### Community 59 - "locks.go"
Cohesion: 0.16
Nodes (10): documentEquations(), floatingObjects(), equationKey(), fieldKey(), imageKey(), objectKeys(), tableKey(), tableStylesPanel() (+2 more)

### Community 60 - "prefsdata_test.go"
Cohesion: 0.27
Nodes (10): EncodePrefs(), ParsePrefs(), TestDwellAndScanSettingsKeepOnlyTheirKnownSteps(), TestEncodedPrefsReadBackTheSame(), TestParsePrefsColourBlindSafeColours(), TestParsePrefsKeepsWhatIsKnownAndDropsTheRest(), TestParsePrefsLanguageThemeAndAutoClose(), TestParsePrefsRefusesWhatIsNotAPreferencesFile() (+2 more)

### Community 62 - "pr.yml"
Cohesion: 0.13
Nodes (14): name, runs-on, timeout-minutes, concurrency, cancel-in-progress, group, jobs, browser-smoke (+6 more)

### Community 63 - "steps"
Cohesion: 0.29
Nodes (12): steps, BASE, GOARCH, GOOS, steps, env, id, if (+4 more)

### Community 64 - "scope.go"
Cohesion: 0.21
Nodes (23): ReadOnly(), encSealedHint(), recoveryCheckDue(), WriteConfig(), forgetStoreMemory(), Capacity(), ConfigKey(), KeysUsedKey() (+15 more)

### Community 65 - "State"
Cohesion: 0.18
Nodes (5): downloadChoices(), State, fidelityReport(), TestFidelityStateChoosesAFormatOnOfferAndReportsIt(), TestImportReportIsKeptWithTheDocument()

### Community 66 - "Development setup"
Cohesion: 0.27
Nodes (10): Pull request checklist, make generate, make lint, make vet test, Code comment rules, Development setup, make generate, make lint (+2 more)

### Community 67 - "Plan"
Cohesion: 0.13
Nodes (14): 7.0 Decisions, Context for a new session, Findings behind this plan, For every pull request, Order and dependencies, Phase 0: Decide scope, Phase 2: Documentation, Phase 3: Split `cmd/opendocs` (+6 more)

### Community 68 - "11. Language tab (`langUI`)"
Cohesion: 0.11
Nodes (18): documentLanguageMenu(), languageMenu(), selectionLanguageMenu(), newLangUI(), generate(), llmAddon(), pairModel(), translateAddon() (+10 more)

### Community 69 - "folderUI"
Cohesion: 0.22
Nodes (5): lastTarget(), newFolderUI(), folderDeps, folderState, folderUI

### Community 71 - "headers_env_test.go"
Cohesion: 0.08
Nodes (29): TestFeatureShots(), TestNetworkVoicesAreChosenOnlyOnPurpose(), TestReadingAloudMarksTheSentenceAndTheWord(), TestTheReaderVoiceIsChosenByAccentAndGender(), TestMain(), Parse(), TestEveryLocationOfNginxConfCarriesAPolicy(), TestMatchFollowsNginxPrecedence() (+21 more)

### Community 72 - "graphify usage rules"
Cohesion: 0.28
Nodes (9): graphify skill (.claude), graphify knowledge graph, graphify CLI lookup commands, graphify-out/graph.json, graphify query, path and explain, graphify-out/GRAPH_REPORT.md, graphify usage rules, graphify update command (+1 more)

### Community 73 - ".run"
Cohesion: 0.14
Nodes (10): signersOf(), versionFor(), cloneConfig(), held, dropLists(), frameSigner(), keeper(), newRecorder() (+2 more)

### Community 74 - "sync.Mutex"
Cohesion: 0.16
Nodes (4): TestOpenAShareLinkFromTheAddress(), headerLog, BearerTransport, noCredentials

### Community 75 - "NewRecoveryKey"
Cohesion: 0.29
Nodes (10): printRecoverySheet(), NewRecoveryKey(), RecoveryQR(), RecoveryFingerprint(), RecoverySheet(), gridOf(), TestRecoveryQRDrawsTheCodeOfTheKeyAndNothingElse(), TestRecoverySheetHasTheQRCodeOnlyWhenAsked() (+2 more)

### Community 76 - "useLocale"
Cohesion: 0.31
Nodes (8): initLocale(), fetchLangPack(), langCodes(), useLocale(), Catalog(), SetLocale(), TestSetLocaleChangesWhatLocaleReads(), TestTAndTnFollowTheLocale()

### Community 77 - "syscall/js.Value"
Cohesion: 0.25
Nodes (10): domPosition(), mirrorComments(), mirrorPosition(), mirrorRoot(), newWrittenPoint(), streamRunes(), streamToDOM(), labelCanvas() (+2 more)

### Community 78 - "shareUI"
Cohesion: 0.31
Nodes (6): pageDoc(), shareParams(), newShareUI(), 9. Share link and server target (`shareUI`), shareDeps, shareUI

### Community 79 - "Arrange"
Cohesion: 0.25
Nodes (12): Arrange(), fit(), markLines(), sheetSize(), drawBleed(), drawMarks(), hexRGB(), TestFitKeepsProportionsAndCentres() (+4 more)

### Community 80 - "targeted-tests.sh"
Cohesion: 0.32
Nodes (6): Continuous integration, Build-tag sets, Test targets, full_run(), targeted-tests.sh script, vet_e2e()

### Community 81 - "publicOffer"
Cohesion: 0.40
Nodes (3): fragmentOf(), publicOffer(), TestPublicLinkPublishesAndTheLinksOpen()

### Community 82 - "Key"
Cohesion: 0.40
Nodes (4): Key, OwnerState, SeqNote(), TestSeqNoteOnlyWhenTheNumberChanged()

### Community 83 - "e2e_encrypt_attacks_test.go"
Cohesion: 0.21
Nodes (13): docsText(), editConfig(), lockWhileLanguageRequestRuns(), reloadToSave(), TestAConfigWithItsSealsStrippedIsRefusedAtUnlock(), TestAForgedJournalIsRefusedInThePage(), TestAGrammarCheckFinishingAfterLockIsDropped(), TestAnOlderGenuineConfigPutBackIsRefusedInThePage() (+5 more)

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
Cohesion: 0.32
Nodes (3): newLocalQueue(), Not extracted, localQueue

### Community 90 - "imagesUI"
Cohesion: 0.06
Nodes (33): installedModel(), diagramAddon(), diagramEditControl(), diagramKindLabel(), diagramReset(), diagramSection(), drawDiagram(), editDiagram() (+25 more)

### Community 91 - "importMarkdown"
Cohesion: 0.20
Nodes (12): importMarkdown(), runCheck(), TestCheckTabFindsTableHeadersAndTypedLists(), TestCheckTabFixesAnEmptyHeading(), TestOperatorMinimumExportGate(), exportHTML(), TestAnInlineEquationStandsInItsSentence(), TestInsertAnEquationRequireItsAlternativeAndExportIt() (+4 more)

### Community 92 - "with"
Cohesion: 0.25
Nodes (8): with, check-latest, go-version, if-no-files-found, name, path, persist-credentials, retention-days

### Community 93 - "Findings"
Cohesion: 0.25
Nodes (7): Findings, Graph maintenance, Inferred edges on `T()` are correct, Knowledge graph findings and follow-up plan, Plan, `ui` bridges 34 communities, Weakly connected nodes are documentation

### Community 94 - "contact_links"
Cohesion: 0.33
Nodes (5): blank_issues_enabled, contact_links, about, name, url

### Community 95 - "Directory"
Cohesion: 0.11
Nodes (5): Alert, AlertKind, Directory, PublishRequest, WatchResult

### Community 96 - "e2e_access_test.go"
Cohesion: 0.52
Nodes (6): openWithPrefs(), TestDwellClickActivatesAControlTheRestingPointerIsOn(), TestDwellClickIsCancelledByMovingAway(), TestDwellClickIsOffUnlessAsked(), TestSwitchScanningHandsTheKeyboardToTheDocumentAndBack(), TestSwitchScanningLightsControlsAndSpaceChoosesOne()

### Community 97 - "e2e_errors_test.go"
Cohesion: 0.52
Nodes (6): checkErrorBox(), TestALockedStoreErrorIsInWordsWithDetailsBehindADisclosure(), TestAnErrorIsTranslated(), TestAnUnknownErrorIsGenericWithDetails(), TestTheStaleTabErrorHidesTheGoText(), visible()

### Community 98 - "Dir"
Cohesion: 0.09
Nodes (13): chosenServerStore(), Checked, nothing found, Findings recorded, not fixed in Phase 7, Findings to fix, Whole-repository review, 2026-12-20, Dir, dirMarks, ConfirmedServer() (+5 more)

### Community 99 - "lint"
Cohesion: 0.50
Nodes (4): lint, name, runs-on, timeout-minutes

### Community 100 - "targeted-tests"
Cohesion: 0.50
Nodes (4): targeted-tests, name, runs-on, timeout-minutes

### Community 101 - "NewKey"
Cohesion: 0.26
Nodes (4): change, NewKey, checkNew(), recoverable()

### Community 103 - ".prefsPanel"
Cohesion: 0.19
Nodes (7): pickPrefsFile(), onOff(), prefGroups(), prefsButton(), prefSettings(), choice, setting

### Community 104 - "e2e_zine_test.go"
Cohesion: 0.24
Nodes (8): exportImposed(), TestAMiniZineExportsAsAnImposedPDF(), TestAPerfectBoundBookExportsAsAnImposedPDF(), TestASaddleStitchBookletExportsAsAnImposedPDF(), TestThePreviewShowsTheImposedSides(), PercentRect, PreviewBox, PreviewSide

### Community 105 - ".mediaSections"
Cohesion: 0.33
Nodes (6): documentMedia(), mediaErrors(), mediaItem(), safeMediaURL(), syncMediaMarks(), mediaRef

### Community 106 - "playback"
Cohesion: 0.18
Nodes (4): startRecorder(), playback, webAudio, recorder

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

### Community 112 - "e2e_folder_test.go"
Cohesion: 0.70
Nodes (4): resetFolder(), TestAFolderWhosePermissionLapsedNeedsAClick(), TestAFolderWhosePermissionLapsesDuringTheSession(), TestSavingToAChosenFolder()

### Community 118 - "env"
Cohesion: 0.40
Nodes (5): EXPERIMENTAL, GH_TOKEN, RUN_URL, TESTS, env

### Community 121 - "run"
Cohesion: 0.40
Nodes (5): run, default, description, options, type

### Community 122 - "webSpeechEngine"
Cohesion: 0.11
Nodes (11): pickVoice(), speechAPI(), speechSupported(), onOff(), runeIndexAt(), TestOnOff(), TestRuneIndexAtFindsTheRuneHoldingAUnit(), TestUTF16IndexCountsSurrogatePairs() (+3 more)

### Community 123 - "What moves together"
Cohesion: 0.08
Nodes (20): newEncUI(), locationNodes(), Architecture, Packages, Serving, Storage and encryption, Two WebAssembly programs, Design: moving the directory, owner and panel code into `internal/enc` (+12 more)

### Community 125 - "addonjs.go"
Cohesion: 0.19
Nodes (6): Get(), Has(), putFloat32(), TestPutFloat32IsLittleEndian(), jsRuntime, localWhisper

### Community 130 - "e2e_axe_test.go"
Cohesion: 0.20
Nodes (8): The about page, Turning the site on, TestAboutPageHasNoAccessibilityViolationsAxe(), TestDialogFocusIsTrappedAndReturned(), TestMenuEntryChosenWithTheKeyboard(), TestMenusAreOperatedWithTheArrowKeys(), TestNoAccessibilityViolationsAxe(), TestSidePanelTabsAreOperatedWithTheArrowKeys()

### Community 131 - "Register"
Cohesion: 0.24
Nodes (4): Exporters(), Register(), exporter, request

### Community 132 - "Layout"
Cohesion: 0.25
Nodes (9): Layouts(), Preview(), everyPageOnce(), TestEveryPageIsPlacedOnce(), TestExtremeOptionsLeaveRoomForThePages(), TestPreviewCapsTheSidesAndRefusesNonsense(), TestPreviewMatchesTheImposedSides(), TestPreviewShowsTheOptionsInsideTheSheet() (+1 more)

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

### Community 140 - "configExtra"
Cohesion: 0.50
Nodes (3): configExtra, fontDraft, shareIncoming

### Community 143 - ".watchPanel"
Cohesion: 0.21
Nodes (3): LogKeyFingerprint(), NormalizeFingerprint(), TestLogKeyFingerprintsAreComparable()

### Community 145 - "tests"
Cohesion: 0.50
Nodes (4): tests, default, description, type

### Community 147 - "main_live.go"
Cohesion: 0.13
Nodes (7): scrubToken(), AllowedEndpoint(), TestAllowedEndpoint(), EraseWordMatches(), TestEraseWordIsExact(), TestWithoutQueryParam(), WithoutQueryParam()

## Knowledge Gaps
- **29 isolated node(s):** `github.com/elaous/opendocs`, `Code of Conduct enforcement reporting`, `Seven-day acknowledgement target`, `Browser tests`, `axe-core test-only dependency` (+24 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 498 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **35 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `ui` connect `ui` to `a11yUI`, `publicUI`, `main`, `github.com/elaous/gojiberry/canvas.TextFlow`, `State`, `State`, `T`, `v0.1.0 - 2026-12-20`, `Library`, `searchkeep_test.go`, `flowDoc`, `privacyUI`, `spellPanel`, `opendocs/main.go`, `addons.go`, `pushnotify.go`, `prefsUI`, `collabUI`, `locks.go`, `State`, `Plan`, `11. Language tab (`langUI`)`, `folderUI`, `shareUI`, `Arrange`, `queue.go`, `imagesUI`, `Findings`, `Dir`, `What moves together`, `Register`?**
  _High betweenness centrality (0.100) - this node is a cross-community bridge._
- **Are the 136 inferred relationships involving `T()` (e.g. with `addonLabel()` and `diagramEditControl()`) actually correct?**
  _`T()` has 136 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/elaous/opendocs`, `Code of Conduct enforcement reporting`, `Seven-day acknowledgement target` to the rest of the system?**
  _29 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.018812173741751207 - nodes in this community are weakly interconnected._
- **Why does `T()` connect `T` to `testing.T`, `ui`, `github.com/elaous/xango.Node`, `a11yUI`, `Client`, `.encPeople`, `publicUI`, `main`, `github.com/elaous/gojiberry/canvas.TextFlow`, `go_pkg_time`, `State`, `State`, `v0.1.0 - 2026-12-20`, `UI`, `Library`, `searchkeep_test.go`, `readaloud_js.go`, `privacyUI`, `DirError`, `github.com/elaous/gojiberry/docstore.Adapter`, `addons.go`, `pushnotify.go`, `prefsUI`, `collabUI`, `prefsdata_test.go`, `scope.go`, `State`, `11. Language tab (`langUI`)`, `useLocale`, `syscall/js.Value`, `shareUI`, `Key`, `imagesUI`, `Findings`, `Dir`, `.prefsPanel`, `.mediaSections`, `What moves together`, `.watchPanel`?**
  _High betweenness centrality (0.088) - this node is a cross-community bridge._
- **Are the 34 inferred relationships involving `ui` (e.g. with `v0.1.0 - 2026-12-20` and `Split one feature off `ui``) actually correct?**
  _`ui` has 34 INFERRED edges - model-reasoned connections that need verification._
- **Should `ui` be split into smaller, more focused modules?**
  _Cohesion score 0.05052631578947368 - nodes in this community are weakly interconnected._