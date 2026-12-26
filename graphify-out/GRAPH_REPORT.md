# Graph Report - opendocs  (2026-12-26)

## Corpus Check
- 333 files · ~272,028 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 11 file(s) not represented in the graph (top: (none) 8, .manifest 1, .xg 1)

## Summary
- 3001 nodes · 9562 edges · 161 communities (124 shown, 37 thin omitted)
- Extraction: 79% EXTRACTED · 21% INFERRED · 0% AMBIGUOUS · INFERRED: 2031 edges (avg confidence: 0.86)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `6a6f4e66`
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
- export.go
- publicUI
- scriptsPanel
- Host for stage 2
- steps
- panel_js.go
- e2e_images_test.go
- github.com/elaous/gojiberry/canvas.TextFlow
- go_pkg_time
- confirmDialog
- with
- e2e_ghost_test.go
- State
- State
- attacks_test.go
- Owner
- steps
- OpenDocs commercial licence
- v0.1.0 - 2026-12-20
- T
- transaction_owners_test.go
- v0.1.0 - 2026-12-20
- Impose
- UI
- Prefs
- Library
- context.Context
- searchkeep_test.go
- e2e_privacy_test.go
- zine_test.go
- readaloud_js.go
- Arrange
- flowDoc
- privacyUI
- steps
- DirError
- spellPanel
- accessUI
- .run
- opendocs/main.go
- addons.go
- github.com/elaous/gojiberry/e2etest.Tab
- .Speak
- attributes
- prefsUI
- deploy
- anchored
- main
- mapform_test.go
- Store
- body
- .golangci.yml
- Key
- prefsdata_test.go
- a11yRuns
- pr.yml
- steps
- scope.go
- State
- Development setup
- Plan
- 11. Language tab (`langUI`)
- turnOn
- Root own-work files
- headers_env_test.go
- graphify usage rules
- transaction_owners_test.go
- TestLockClearsTranslationsIssuesAndReplyDrafts
- NewRecoveryKey
- useLocale
- readaloud_js.go
- Directory
- .Section
- targeted-tests.sh
- publicOffer
- filippo.io/age.Identity
- syscall/js.Value
- footerProps
- e2e.yml
- experimental
- updates
- with
- queue.go
- imagesUI
- github.com/elaous/gojiberry/docstore.Adapter
- with
- Findings
- contact_links
- addonjs.go
- e2e_access_test.go
- e2e_encrypt_attacks_test.go
- Dir
- lint
- targeted-tests
- playback
- e2e-report.py
- pushnotify.go
- front
- github.com/elaous/gojiberry/canvas.TextFlow
- e2e_encrypt_test.go
- Private vulnerability reporting
- End-to-end tests
- NoRoomError
- Formats and fidelity
- Design: a Content Security Policy without `'unsafe-inline'` (PLAN.md Phase 5.2)
- .panel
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
- e2e_axe_test.go
- features.md
- wasm_exec.js (Go project)
- .finishUnlock
- Preview
- openVoiceCache
- people_test.go
- e2e_errors_test.go
- e2e_zine_test.go
- 40-opendocs-headers.sh
- e2e
- Release checklist
- Transparency manifest
- time.Time
- ShownError
- boot.js
- .watchPanel
- e2e_folder_test.go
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
- printlayout.go
- readerSet
- policy.go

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
- ``ui` bridges 34 communities` --references--> `ui`  [INFERRED]
  docs/plans/graph-findings.md → cmd/opendocs/main.go
- `Phase 6: Split the `ui` struct by feature` --references--> `ui`  [INFERRED]
  PLAN.md → cmd/opendocs/main.go
- `Steps` --references--> `ui`  [INFERRED]
  PLAN.md → cmd/opendocs/main.go
- `2. Images` --references--> `mapHolder`  [INFERRED]
  docs/ui-split.md → cmd/opendocs/map.go
- `Inferred edges on `T()` are correct` --references--> `T()`  [INFERRED]
  docs/plans/graph-findings.md → internal/uikit/i18n.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **graphify usage rules** — claude_graphify_rules, claude_graphify_graph_json, claude_graphify_cli, claude_graphify_wiki_index, claude_graphify_report [EXTRACTED 1.00]
- **Dual licence framework** — commercial_agpl_v3, commercial_licence, contributing_licence_of_contributions, readme_licence, third_party_notices_inventory [INFERRED 0.85]
- **Pull request quality gate** — _github_pull_request_template_checklist, _github_pull_request_template_make_vet_test, _github_pull_request_template_make_lint, _github_pull_request_template_make_generate, contributing_pr_rules [INFERRED 0.85]

## Communities (161 total, 37 thin omitted)

### Community 0 - "testing.T"
Cohesion: 0.02
Nodes (123): TestWatchMyAddress(), TestAboutTabShowsTheCreditAndTheSourceLink(), TestRightToLeftParagraphInTheEditor(), TestColumnCommands(), TestConsoleTabRunsCommandsOnTheDocuments(), TestCrashCodesAreSeparateAndScrubbed(), siteWithNginxHeaders(), TestOnlineScriptFrameKeepsTheSandboxAttributeAndAnOpaqueDestination() (+115 more)

### Community 1 - "ui"
Cohesion: 0.05
Nodes (42): Split one feature off `ui`, syncComboboxAttrs(), fileType(), newConsole(), documentLanguageMenu(), languageMenu(), selectionLanguageMenu(), formsTab() (+34 more)

### Community 2 - "github.com/elaous/xango.Node"
Cohesion: 0.11
Nodes (28): aboutLink(), aboutPanel(), outlinePanel(), tocControls(), OwnerPubFingerprint(), checkStyle(), addRepositoryForm(), catalogueList() (+20 more)

### Community 3 - "go_pkg_strings"
Cohesion: 0.07
Nodes (6): TestInsertAMapFromAPlusCodeAndFromAnAddress(), recordPhrase(), TestSpeechContributionIsShownConfirmedAndWithdrawable(), TestSpeechLearnsFromACorrection(), TestSpeechRecordingsAreKeptSealedAndRemoved(), TestServiceWorkerKeepsTheAppForRepeatVisits()

### Community 4 - "extras.go"
Cohesion: 0.10
Nodes (5): scrubToken(), TestWithoutQueryParam(), WithoutQueryParam(), formsHolder, formsState

### Community 5 - "a11yUI"
Cohesion: 0.21
Nodes (8): a11yObjects(), newA11yUI(), 8. Reading copy (`a11yUI`), OrderByPosition(), TestFloatingObjectsAreReadWhereTheyAre(), a11yDeps, a11yUI, PlacedBlock

### Community 6 - "Client"
Cohesion: 0.15
Nodes (10): Client, enrollmentOf(), failure(), OwnerFingerprint(), TestDirectoryClientAgainstTheDemoServer(), TestOwnerKeyEnrollmentAndSignedPublish(), TestRequireOwnerReturnsTheRowsWithErrUnenrolled(), TestRotateAndResetTheOwnerKey() (+2 more)

### Community 7 - "export.go"
Cohesion: 0.15
Nodes (13): main(), Exporters(), Format(), Handle(), LayoutOf(), Register(), themeBackground(), TestFormatNamesRoundTrip() (+5 more)

### Community 8 - "publicUI"
Cohesion: 0.16
Nodes (6): decodePublic(), newPublic(), publicPanel(), publicStore(), setNoindex(), publicUI

### Community 9 - "scriptsPanel"
Cohesion: 0.19
Nodes (7): formatToolbar(), titleOf(), builtinCommands(), runScript(), scriptsPanel(), stopScript(), scriptHost

### Community 10 - "Host for stage 2"
Cohesion: 0.13
Nodes (9): loadFormKey(), ExportOwnerKey(), ImportOwnerKey(), WebKey, openOwnerDB(), webOwnerDelete(), webOwnerImport(), WebOwnerLoad() (+1 more)

### Community 11 - "steps"
Cohesion: 0.25
Nodes (8): steps, continue-on-error, id, if, name, run, shell, uses

### Community 12 - "panel_js.go"
Cohesion: 0.16
Nodes (4): signerFingerprint(), Options, UnreadableError, sendError

### Community 13 - "e2e_images_test.go"
Cohesion: 0.06
Nodes (38): importMarkdown(), runCheck(), TestCheckTabFindsTableHeadersAndTypedLists(), TestCheckTabFixesAnEmptyHeading(), TestOperatorMinimumExportGate(), itoa(), TestAccessibilityAndTranslation(), TestCheckTabListsFindingsAndGoesToThem() (+30 more)

### Community 14 - "github.com/elaous/gojiberry/canvas.TextFlow"
Cohesion: 0.11
Nodes (10): sealNote(), sealProps(), formFieldOffset(), formKindLabel(), formProblemText(), newFormsUI(), tableOfField(), Event() (+2 more)

### Community 16 - "confirmDialog"
Cohesion: 0.25
Nodes (17): Tests per pull request, TestTheKeyDirectoryFromALinkIsNeverAppliedUnasked(), saveConfidential(), TestAClosedPasskeyPromptIsExplainedAndRetriedWithoutAnotherPasskey(), TestEraseTheEncryptedStore(), TestHiddenNamesAreDrawnTranslatedAndStoredInEnglish(), TestLockClosesTheOpenDocumentAndAsksAboutUnsavedEdits(), TestNoAccessibilityViolationsAxeInTheKeyDirectory() (+9 more)

### Community 17 - "with"
Cohesion: 0.07
Nodes (35): name, permissions, runs-on, steps, timeout-minutes, concurrency, cancel-in-progress, group (+27 more)

### Community 18 - "e2e_ghost_test.go"
Cohesion: 0.10
Nodes (28): ghostText(), openGhost(), TestGhostTextEscapeAndEnter(), TestGhostTextInTheMiddleOfALine(), TestGhostTextIsAcceptedByTabAlone(), TestGhostTextIsAnnouncedPolitely(), TestGhostTextIsOffByDefault(), TestFloatingNoteIsReadWhereItIsOnTheSheet() (+20 more)

### Community 19 - "State"
Cohesion: 0.12
Nodes (7): loadBucket(), CheckDue(), TestCheckDue(), newLinks(), New(), Links, State

### Community 20 - "State"
Cohesion: 0.06
Nodes (16): Callbacks, State, statusBar(), hubURL(), keepToken(), keptToken(), liveProps(), tokenKey() (+8 more)

### Community 21 - "attacks_test.go"
Cohesion: 0.17
Nodes (23): anchoredRig(), linkBy(), TestAConfigWithoutSealsIsRefusedWhateverItsVersion(), TestAForgedJournalCannotRekeyTheStoreToAnAttacker(), TestAJournalOnTheRealListSignedByAStrangerIsNotFinished(), TestAMissingOrCorruptConfigOverEncryptedFilesIsNotEncryptionOff(), TestAnEnableJournalOverAStoreWithOwnersIsRefused(), TestAnOldLinkIsNotReplayedAsAJournalOverALaterCopyOfTheList() (+15 more)

### Community 22 - "Owner"
Cohesion: 0.17
Nodes (27): ownersHash(), bindingFor(), hasOwnerKey(), hasSigner(), journalLink(), linkMessage(), linkMessageN(), linkRecorded() (+19 more)

### Community 23 - "steps"
Cohesion: 0.06
Nodes (30): concurrency, cancel-in-progress, group, GOARCH, GOOS, name, runs-on, steps (+22 more)

### Community 24 - "OpenDocs commercial licence"
Cohesion: 0.09
Nodes (30): Contributor Covenant 2.1, Contributor Covenant Code of Conduct, GNU AGPL v3, OpenDocs commercial licence, LICENSE file, NOTICE file, Commercial licence request via issue, Before you start (+22 more)

### Community 25 - "v0.1.0 - 2026-12-20"
Cohesion: 0.19
Nodes (7): Changelog, Unreleased, v0.1.0 - 2026-12-20, newSpeechUI(), searchAllUI, speechDeps, speechUI

### Community 26 - "T"
Cohesion: 0.09
Nodes (20): diagramAddon(), diagramKindLabel(), diagramSection(), drawDiagram(), validSVG(), setLocale(), hintColour(), hintPhrase() (+12 more)

### Community 27 - "transaction_owners_test.go"
Cohesion: 0.13
Nodes (38): TestRestoreRebuildsTheConfigFromAKeyThatOpensTheFiles(), TestRoomIsCountedInStorageUnitsWithAMargin(), NewPasskeyKey(), NewRecoveryKey(), doc(), encryptedRig(), newRig(), newRigOver() (+30 more)

### Community 28 - "v0.1.0 - 2026-12-20"
Cohesion: 0.27
Nodes (9): exportGate(), fixLabel(), floatingObjects(), newCheckUI(), operatorGateFloor(), 7. Check tab and gated export (`checkUI`), checkDeps, checkState (+1 more)

### Community 29 - "Impose"
Cohesion: 0.19
Nodes (15): drawBleed(), drawMarks(), hexRGB(), Impose(), pageSizes(), SheetSizes(), inflated(), sourcePDF() (+7 more)

### Community 30 - "UI"
Cohesion: 0.09
Nodes (8): UI, FirstUseError, Explain(), TestExplainAppendsTheCauseOfAFailedRollback(), TestExplainFillsTheNumbers(), TestExplainPassesOthersAndHandledThrough(), ownerList(), Slot()

### Community 31 - "Prefs"
Cohesion: 0.27
Nodes (9): prefsSyncOn(), applyPrefs(), historySteps(), loadPrefs(), lowMemory(), rootAttrs(), setPrefs(), EncodePrefs() (+1 more)

### Community 32 - "Library"
Cohesion: 0.16
Nodes (10): item(), newLibrary(), TestConfigIsMadeAgainWhenTheServerChanges(), TestItemNames(), TestSavedThemesComeFromTheDeviceCopy(), TestStateStartsOffAndKeepsTheDefaultSet(), TestThemeTravelsWithTheDocument(), Host (+2 more)

### Community 33 - "context.Context"
Cohesion: 0.08
Nodes (10): Host, faultyRaw, origFile, readOnly, recorder, Of(), lapseAdapter, jsFetcher (+2 more)

### Community 34 - "searchkeep_test.go"
Cohesion: 0.06
Nodes (57): DeviceSecret(), openSearchDB(), recoverTo(), deltaName(), dropDeltas(), keepChange(), keepIndex(), keptName() (+49 more)

### Community 35 - "e2e_privacy_test.go"
Cohesion: 0.16
Nodes (17): contains(), openOnSettingsServer(), settingsSite(), TestAFontOfMyOwnIsKeptAndUsable(), TestPreferencesFollowThePersonWhenAsked(), TestShareAThemeAsAFile(), TestLocalLogShowsAndExportsWhatWasSent(), TestPrivacySettingsAreInThePreferencesMenu() (+9 more)

### Community 36 - "zine_test.go"
Cohesion: 0.16
Nodes (24): Layouts(), nested(), Padded(), Sheets(), Sides(), everyPageOnce(), TestBookletSheetGrowsByTheBleedAndMarks(), TestEveryPageIsPlacedOnce() (+16 more)

### Community 37 - "readaloud_js.go"
Cohesion: 0.27
Nodes (10): withoutBlank(), networkVoices(), readerMenu(), ReadMenu(), voiceMenu(), voiceNote(), ensureHosted(), hostedAvailable() (+2 more)

### Community 38 - "Arrange"
Cohesion: 0.25
Nodes (14): Add a zine layout, Arrange(), fit(), markLines(), sheetSize(), spineEdge(), TestFitKeepsProportionsAndCentres(), Box (+6 more)

### Community 40 - "privacyUI"
Cohesion: 0.16
Nodes (7): browserFamily(), dntOn(), newPrivacy(), sampleLabel(), tabValue(), formsDeps, privacyUI

### Community 41 - "steps"
Cohesion: 0.10
Nodes (20): name, runs-on, steps, timeout-minutes, jobs, full-tests, name, on (+12 more)

### Community 42 - "DirError"
Cohesion: 0.29
Nodes (4): keepFormKey(), DirError(), TestDirErrorNamesTheDirectoryFailures(), SignerFor()

### Community 43 - "spellPanel"
Cohesion: 0.17
Nodes (4): newSearchAllUI(), findState, searchAllDeps, spellState

### Community 44 - "accessUI"
Cohesion: 0.29
Nodes (6): dwellMillis(), scanMillis(), scanName(), setAccess(), usable(), accessUI

### Community 45 - ".run"
Cohesion: 0.18
Nodes (8): change, cloneConfig(), sameConfig(), dropLists(), frameSigner(), keeper(), newRecorder(), storedUnits()

### Community 46 - "opendocs/main.go"
Cohesion: 0.07
Nodes (6): filesReply, CallFiles(), startFilesWorker(), configExtra, fontDraft, shareIncoming

### Community 47 - "addons.go"
Cohesion: 0.15
Nodes (13): a(), addonInstall(), addonLabel(), addonModels(), addonRemove(), nonEmpty(), newAddonsUI(), askSpellAddon() (+5 more)

### Community 48 - "github.com/elaous/gojiberry/e2etest.Tab"
Cohesion: 0.22
Nodes (12): submitSteps(), submitSteps(), checkLink(), newLink(), TestShareLinks(), indexLine(), sealedIndex(), searchFor() (+4 more)

### Community 49 - ".Speak"
Cohesion: 0.33
Nodes (6): onOff(), runeIndexAt(), TestOnOff(), TestRuneIndexAtFindsTheRuneHoldingAUnit(), TestUTF16IndexCountsSurrogatePairs(), utf16Index()

### Community 50 - "attributes"
Cohesion: 0.13
Nodes (14): description, label, options, render, value, body, attributes, id (+6 more)

### Community 51 - "prefsUI"
Cohesion: 0.10
Nodes (13): fontItem(), pickFile(), pickPrefsFile(), newPrefsUI(), onOff(), prefGroups(), prefsButton(), prefSettings() (+5 more)

### Community 52 - "deploy"
Cohesion: 0.07
Nodes (28): concurrency, cancel-in-progress, group, environment, name, runs-on, steps, timeout-minutes (+20 more)

### Community 54 - "main"
Cohesion: 0.07
Nodes (22): mirrorComments(), newCollabUI(), readTime(), statsPanel(), statsState(), rememberTarget(), resetBinding(), main() (+14 more)

### Community 55 - "mapform_test.go"
Cohesion: 0.18
Nodes (12): Config(), AddressOK(), clients(), find(), hasAttr(), host(), TestAddressOK(), TestClientsAreKeptUntilTheAddressesChange() (+4 more)

### Community 56 - "Store"
Cohesion: 0.09
Nodes (4): Store, checkNew(), recoverable(), recipientRows()

### Community 57 - "body"
Cohesion: 0.17
Nodes (11): description, label, body, attributes, id, type, validations, description (+3 more)

### Community 58 - ".golangci.yml"
Cohesion: 0.17
Nodes (11): exclude-functions, formatters, enable, linters, default, enable, settings, run (+3 more)

### Community 59 - "Key"
Cohesion: 0.15
Nodes (5): Key, OwnerState, PublishRequest, SeqNote(), TestSeqNoteOnlyWhenTheNumberChanged()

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
Cohesion: 0.05
Nodes (43): authorOrSomeone(), commentSignature(), pageDoc(), shareParams(), lastTarget(), newFolderUI(), newShareUI(), 10. Collaboration notices (`collabUI`) (+35 more)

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
Cohesion: 0.15
Nodes (11): newLangUI(), generate(), llmAddon(), pairModel(), translateAddon(), 11. Language tab (`langUI`), langDeps, langState (+3 more)

### Community 69 - "turnOn"
Cohesion: 0.20
Nodes (15): GenerateOwnerKey(), TestOwnerMarksOfOtherPeoplesRows(), TestWatchNamesAResetOfTheOwnerKey(), TestAChangedKeyListIsRefusedAtUnlock(), turnOn(), storedOwnerKeyProbe(), TestCheckTheRecoveryKeyWithoutUsingIt(), TestConfirmAnotherPersonsOwnerKey() (+7 more)

### Community 71 - "headers_env_test.go"
Cohesion: 0.07
Nodes (30): isUI(), keys(), main(), TestFeatureShots(), TestMain(), Parse(), TestEveryLocationOfNginxConfCarriesAPolicy(), TestMatchFollowsNginxPrecedence() (+22 more)

### Community 72 - "graphify usage rules"
Cohesion: 0.28
Nodes (9): graphify skill (.claude), graphify knowledge graph, graphify CLI lookup commands, graphify-out/graph.json, graphify query, path and explain, graphify-out/GRAPH_REPORT.md, graphify usage rules, graphify update command (+1 more)

### Community 73 - "transaction_owners_test.go"
Cohesion: 0.10
Nodes (34): TestAnOlderValidConfigPutBackIsRefused(), TestHooksNameTheUnlockingKeyAndReportProgress(), TestRemovingTheKeyThatSignedTheIndexSignsItAgain(), NewSSHKey(), New(), sshKeyPair(), ParseKeyList(), keyListEnvelope (+26 more)

### Community 74 - "TestLockClearsTranslationsIssuesAndReplyDrafts"
Cohesion: 0.12
Nodes (7): TestLockClearsTranslationsIssuesAndReplyDrafts(), cors(), TestLanguageTab(), TestOpenAShareLinkFromTheAddress(), headerLog, BearerTransport, noCredentials

### Community 75 - "NewRecoveryKey"
Cohesion: 0.28
Nodes (9): printRecoverySheet(), RecoveryQR(), RecoveryFingerprint(), RecoverySheet(), gridOf(), TestRecoveryQRDrawsTheCodeOfTheKeyAndNothingElse(), TestRecoverySheetHasTheQRCodeOnlyWhenAsked(), TestRecoverySheetHoldsTheKeyAsPlainEscapedText() (+1 more)

### Community 76 - "useLocale"
Cohesion: 0.31
Nodes (8): initLocale(), fetchLangPack(), langCodes(), useLocale(), Catalog(), SetLocale(), TestSetLocaleChangesWhatLocaleReads(), TestTAndTnFollowTheLocale()

### Community 77 - "readaloud_js.go"
Cohesion: 0.21
Nodes (14): 3. Speech, newReader(), pauseReading(), publishRead(), ReadBar(), readErrorWords(), showRead(), skipReading() (+6 more)

### Community 78 - "Directory"
Cohesion: 0.17
Nodes (4): Alert, AlertKind, Directory, WatchResult

### Community 79 - ".Section"
Cohesion: 0.12
Nodes (15): pageBase(), Architecture, Packages, Serving, Storage and encryption, Two WebAssembly programs, Order, Packages (+7 more)

### Community 80 - "targeted-tests.sh"
Cohesion: 0.32
Nodes (6): Continuous integration, Build-tag sets, Test targets, full_run(), targeted-tests.sh script, vet_e2e()

### Community 81 - "publicOffer"
Cohesion: 0.40
Nodes (3): fragmentOf(), publicOffer(), TestPublicLinkPublishesAndTheLinksOpen()

### Community 82 - "filippo.io/age.Identity"
Cohesion: 0.20
Nodes (6): signersOf(), PublicOf(), parseOwner(), parseOwners(), signerPubs(), parseRecipient()

### Community 83 - "syscall/js.Value"
Cohesion: 0.27
Nodes (8): currentSelection(), domPosition(), mirrorPosition(), mirrorRoot(), streamRunes(), streamToDOM(), labelCanvas(), domSelection

### Community 84 - "footerProps"
Cohesion: 0.14
Nodes (12): runningFooter(), runningHeader(), footerProps(), headerParts(), TestRunningFooterDefaultIsPageNumber(), TestRunningFooterFillsFields(), TestRunningFooterFirstAndEven(), TestRunningHeaderDefaultText() (+4 more)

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
Nodes (32): installedModel(), diagramEditControl(), diagramReset(), editDiagram(), replaceDiagram(), pageEndpoint(), describeAddon(), draftNote() (+24 more)

### Community 91 - "github.com/elaous/gojiberry/docstore.Adapter"
Cohesion: 0.22
Nodes (6): HasEncryptedFiles(), Inspect(), bare, New(), newEncStore(), NewOff()

### Community 92 - "with"
Cohesion: 0.25
Nodes (8): with, check-latest, go-version, if-no-files-found, name, path, persist-credentials, retention-days

### Community 93 - "Findings"
Cohesion: 0.25
Nodes (7): Findings, Graph maintenance, Inferred edges on `T()` are correct, Knowledge graph findings and follow-up plan, Plan, `ui` bridges 34 communities, Weakly connected nodes are documentation

### Community 94 - "contact_links"
Cohesion: 0.33
Nodes (5): blank_issues_enabled, contact_links, about, name, url

### Community 95 - "addonjs.go"
Cohesion: 0.19
Nodes (6): Get(), Has(), putFloat32(), TestPutFloat32IsLittleEndian(), jsRuntime, localWhisper

### Community 96 - "e2e_access_test.go"
Cohesion: 0.52
Nodes (6): openWithPrefs(), TestDwellClickActivatesAControlTheRestingPointerIsOn(), TestDwellClickIsCancelledByMovingAway(), TestDwellClickIsOffUnlessAsked(), TestSwitchScanningHandsTheKeyboardToTheDocumentAndBack(), TestSwitchScanningLightsControlsAndSpaceChoosesOne()

### Community 97 - "e2e_encrypt_attacks_test.go"
Cohesion: 0.28
Nodes (12): docsText(), editConfig(), lockWhileLanguageRequestRuns(), reloadToSave(), TestAConfigWithItsSealsStrippedIsRefusedAtUnlock(), TestADeletedOrCorruptConfigIsNotEncryptionOff(), TestAForgedJournalIsRefusedInThePage(), TestAGrammarCheckFinishingAfterLockIsDropped() (+4 more)

### Community 98 - "Dir"
Cohesion: 0.13
Nodes (14): chosenServerStore(), Host for stage 2, Checked, nothing found, Findings recorded, not fixed in Phase 7, Findings to fix, Whole-repository review, 2026-12-20, Dir, dirMarks (+6 more)

### Community 99 - "lint"
Cohesion: 0.50
Nodes (4): lint, name, runs-on, timeout-minutes

### Community 100 - "targeted-tests"
Cohesion: 0.50
Nodes (4): targeted-tests, name, runs-on, timeout-minutes

### Community 101 - "playback"
Cohesion: 0.18
Nodes (4): startRecorder(), playback, webAudio, recorder

### Community 103 - "pushnotify.go"
Cohesion: 0.39
Nodes (11): ensurePush(), pushFail(), pushPost(), pushRegistration(), pushResync(), pushSection(), pushServerOK(), pushSubscription() (+3 more)

### Community 105 - "github.com/elaous/gojiberry/canvas.TextFlow"
Cohesion: 0.07
Nodes (26): goToHeading(), documentEquations(), elementsSections(), selectedText(), findPanel(), equationKey(), fieldKey(), imageKey() (+18 more)

### Community 106 - "e2e_encrypt_test.go"
Cohesion: 0.27
Nodes (8): TestAnInterruptedEnableIsFinishedAfterAReload(), TestAStorageQuotaFailureLeavesTheStoreAsItWas(), TestFirstSSHUnlockOnANewBrowserAsksForTheListFingerprint(), sshKeyPair(), storedText(), TestEncryptedStore(), TestEncryptedStorePasskeyNeedsASecondKey(), TestEncryptedStoreWithAnSSHKey()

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

### Community 112 - ".panel"
Cohesion: 0.24
Nodes (9): lifeLabel(), personLifeLabel(), personLifeOptions(), roleLabel(), TestLinkLabelsFallBack(), SelectOf(), When(), TestSelectOfSelectsTheCurrentValue() (+1 more)

### Community 118 - "env"
Cohesion: 0.40
Nodes (5): EXPERIMENTAL, GH_TOKEN, RUN_URL, TESTS, env

### Community 121 - "run"
Cohesion: 0.40
Nodes (5): run, default, description, options, type

### Community 122 - "webSpeechEngine"
Cohesion: 0.15
Nodes (5): pickVoice(), speechAPI(), speechSupported(), webSpeech, webSpeechEngine

### Community 123 - "What moves together"
Cohesion: 0.13
Nodes (14): newEncUI(), locationNodes(), Design: moving the directory, owner and panel code into `internal/enc`, Findings, Order of pull requests, Risks, What moves together, ownerAlert (+6 more)

### Community 125 - "e2e_axe_test.go"
Cohesion: 0.20
Nodes (8): The about page, Turning the site on, TestAboutPageHasNoAccessibilityViolationsAxe(), TestDialogFocusIsTrappedAndReturned(), TestMenuEntryChosenWithTheKeyboard(), TestMenusAreOperatedWithTheArrowKeys(), TestNoAccessibilityViolationsAxe(), TestSidePanelTabsAreOperatedWithTheArrowKeys()

### Community 131 - "Preview"
Cohesion: 0.33
Nodes (7): Preview(), TestPreviewCapsTheSidesAndRefusesNonsense(), TestPreviewMatchesTheImposedSides(), TestPreviewShowsTheOptionsInsideTheSheet(), PercentRect, PreviewBox, PreviewSide

### Community 132 - "openVoiceCache"
Cohesion: 0.46
Nodes (4): From(), openVoiceCache(), voiceURL(), cacheStore

### Community 133 - "people_test.go"
Cohesion: 0.36
Nodes (8): newState(), TestHandleCharsAreReplaced(), TestHandleOfUsesTheNameBeforeTheAt(), TestHandlesOfSharedNamesGetNumberedSuffixes(), TestHasIsCaseInsensitive(), TestLinkLifetimeFollowsTheChosenKey(), TestSnapshotCountsIncomingAndInUse(), TestUnknownAddressHasNoHandle()

### Community 134 - "e2e_errors_test.go"
Cohesion: 0.52
Nodes (6): checkErrorBox(), TestALockedStoreErrorIsInWordsWithDetailsBehindADisclosure(), TestAnErrorIsTranslated(), TestAnUnknownErrorIsGenericWithDetails(), TestTheStaleTabErrorHidesTheGoText(), visible()

### Community 135 - "e2e_zine_test.go"
Cohesion: 0.43
Nodes (6): exportImposed(), TestAMiniZineExportsAsAnImposedPDF(), TestAPerfectBoundBookExportsAsAnImposedPDF(), TestASaddleStitchBookletExportsAsAnImposedPDF(), TestPrintOptionsGrowTheImposedSheet(), TestThePreviewShowsTheImposedSides()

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

### Community 140 - "time.Time"
Cohesion: 0.33
Nodes (3): ownerUI, lastUsedHere(), publicSaved

### Community 143 - ".watchPanel"
Cohesion: 0.21
Nodes (3): LogKeyFingerprint(), NormalizeFingerprint(), TestLogKeyFingerprintsAreComparable()

### Community 144 - "e2e_folder_test.go"
Cohesion: 0.70
Nodes (4): resetFolder(), TestAFolderWhosePermissionLapsedNeedsAClick(), TestAFolderWhosePermissionLapsesDuringTheSession(), TestSavingToAChosenFolder()

### Community 145 - "tests"
Cohesion: 0.50
Nodes (4): tests, default, description, type

### Community 158 - "printlayout.go"
Cohesion: 0.83
Nodes (3): evenFields(), firstFields(), printPanel()

## Knowledge Gaps
- **29 isolated node(s):** `github.com/elaous/opendocs`, `Code of Conduct enforcement reporting`, `Seven-day acknowledgement target`, `Browser tests`, `axe-core test-only dependency` (+24 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 499 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **37 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `T()` connect `T` to `ui`, `github.com/elaous/xango.Node`, `a11yUI`, `Client`, `publicUI`, `scriptsPanel`, `Host for stage 2`, `github.com/elaous/gojiberry/canvas.TextFlow`, `go_pkg_time`, `State`, `State`, `v0.1.0 - 2026-12-20`, `v0.1.0 - 2026-12-20`, `UI`, `Prefs`, `Library`, `readaloud_js.go`, `privacyUI`, `DirError`, `addons.go`, `prefsUI`, `main`, `Store`, `Key`, `scope.go`, `State`, `11. Language tab (`langUI`)`, `useLocale`, `readaloud_js.go`, `.Section`, `syscall/js.Value`, `imagesUI`, `github.com/elaous/gojiberry/docstore.Adapter`, `Findings`, `Dir`, `pushnotify.go`, `github.com/elaous/gojiberry/canvas.TextFlow`, `.panel`, `What moves together`, `.watchPanel`, `printlayout.go`?**
  _High betweenness centrality (0.107) - this node is a cross-community bridge._
- **Are the 136 inferred relationships involving `T()` (e.g. with `addonLabel()` and `diagramEditControl()`) actually correct?**
  _`T()` has 136 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/elaous/opendocs`, `Code of Conduct enforcement reporting`, `Seven-day acknowledgement target` to the rest of the system?**
  _29 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.01925314714905321 - nodes in this community are weakly interconnected._
- **Why does `ui` connect `ui` to `a11yUI`, `export.go`, `publicUI`, `scriptsPanel`, `github.com/elaous/gojiberry/canvas.TextFlow`, `State`, `State`, `v0.1.0 - 2026-12-20`, `T`, `v0.1.0 - 2026-12-20`, `Library`, `searchkeep_test.go`, `Arrange`, `flowDoc`, `privacyUI`, `spellPanel`, `opendocs/main.go`, `addons.go`, `prefsUI`, `main`, `scope.go`, `State`, `Plan`, `11. Language tab (`langUI`)`, `.Section`, `queue.go`, `imagesUI`, `Findings`, `Dir`, `pushnotify.go`, `github.com/elaous/gojiberry/canvas.TextFlow`, `What moves together`, `time.Time`, `printlayout.go`?**
  _High betweenness centrality (0.075) - this node is a cross-community bridge._
- **Are the 34 inferred relationships involving `ui` (e.g. with `v0.1.0 - 2026-12-20` and `Split one feature off `ui``) actually correct?**
  _`ui` has 34 INFERRED edges - model-reasoned connections that need verification._
- **Should `ui` be split into smaller, more focused modules?**
  _Cohesion score 0.0518326545723806 - nodes in this community are weakly interconnected._