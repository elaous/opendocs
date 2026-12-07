# Graph Report - opendocs  (2026-12-07)

## Corpus Check
- 258 files · ~237,953 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 9 file(s) not represented in the graph (top: (none) 7, .xg 1, .conf 1)

## Summary
- 2480 nodes · 7914 edges · 130 communities (99 shown, 31 thin omitted)
- Extraction: 76% EXTRACTED · 24% INFERRED · 0% AMBIGUOUS · INFERRED: 1868 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `285d08b7`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- testing.T
- ui
- github.com/elaous/xango.Node
- go_pkg_strings
- extras.go
- github.com/elaous/gojiberry/canvas.TextFlow
- Key Enrollment Client
- Encrypted Store Tests
- Fidelity & Import Report
- main
- Owner Keys
- steps
- Encryption Panel
- e2e_images_test.go
- formsPanel
- turnOn
- Code Scanning CI
- e2e_ghost_test.go
- Share Panel & ACL
- Doc
- Attack Resistance Tests
- encstore.Store
- Security CI
- Licences & Conduct
- e2e_encrypt_test.go
- Speech Coach
- Recovery Keys
- T
- scriptsPanel
- encUI
- Prefs
- Preferences Sync
- Faulty Storage Healing
- newSearchRig
- e2e_privacy_test.go
- SealedVault
- readaloud.go
- Piper Voice
- Script Formatting
- privacyUI
- Nightly CI
- voicesources.go
- Speech Handlers
- Switch Access
- searchkeep_test.go
- filesworker_js.go
- addons.go
- github.com/elaous/gojiberry/e2etest.Tab
- pushnotify.go
- Bug Report Template
- prefsettings.go
- configsync.go
- Anchored Bindings
- searchkeep.go
- map.go
- Front Store
- Feature Request Template
- Golangci Config
- locks.go
- prefsdata_test.go
- .mirrorBlocks
- PR Workflow
- CI Matrix Env
- Spell & Find
- openSearchDB
- Contributing Guide
- Plan
- Grammar & Translate
- main_live.go
- Root own-work files
- pagecheck_test.go
- Graphify Integration
- readPicture
- headerLog
- RecoverySheet
- langload.go
- syscall/js.Value
- HTTP Transport
- e2e_a11y_test.go
- CI & Test Targets
- publicOffer
- encowner_webkey.go
- e2e_encrypt_attacks_test.go
- Console
- e2e.yml
- tests
- Dependabot
- Workflow Step Inputs
- CRDT Queue
- hintControls
- Local Translation
- with
- Findings
- Issue Config
- Owner Alerts
- e2e_access_test.go
- e2e_errors_test.go
- recorder
- Lint Job
- Targeted Tests Job
- imageSearchSection
- e2e-report.py
- Architecture
- Server Client
- Shown Errors
- keymapkeep.go
- Reporting Channels
- Browser Tests Docs
- No-Room Error
- Formats and fidelity
- Reference Styles
- e2e_folder_test.go
- Conduct Enforcement
- Commercial Licence
- Opendocs Module
- Build Targets
- README
- env
- Vulnerability Report
- Supported Versions
- run
- experimental
- Changelog
- files-worker.js
- Roadmap
- features.md
- wasm_exec.js (Go project)

## God Nodes (most connected - your core abstractions)
1. `ui` - 287 edges
2. `T()` - 254 edges
3. `main()` - 115 edges
4. `btn()` - 62 edges
5. `dirUI` - 56 edges
6. `para()` - 48 edges
7. `State` - 45 edges
8. `encUI` - 42 edges
9. `recovery()` - 37 edges
10. `lsSet()` - 36 edges

## Surprising Connections (you probably didn't know these)
- `238 inferred edges on `T()` are correct` --references--> `T()`  [INFERRED]
  docs/plans/graph-findings.md → cmd/opendocs/extras.go
- ``ui` bridges 29 communities` --references--> `ui`  [INFERRED]
  docs/plans/graph-findings.md → cmd/opendocs/main.go
- `Plan` --references--> `T()`  [INFERRED]
  docs/plans/graph-findings.md → cmd/opendocs/extras.go
- `Plan` --references--> `ui`  [INFERRED]
  docs/plans/graph-findings.md → cmd/opendocs/main.go
- `Phase 1: Safety net` --references--> `TestDraftDescriptionFromTheDescribeAddon()`  [INFERRED]
  PLAN.md → e2e/e2e_addons_test.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **graphify usage rules** — claude_graphify_rules, claude_graphify_graph_json, claude_graphify_cli, claude_graphify_wiki_index, claude_graphify_report [EXTRACTED 1.00]
- **Dual licence framework** — commercial_agpl_v3, commercial_licence, contributing_licence_of_contributions, readme_licence, third_party_notices_inventory [INFERRED 0.85]
- **Pull request quality gate** — _github_pull_request_template_checklist, _github_pull_request_template_make_vet_test, _github_pull_request_template_make_lint, _github_pull_request_template_make_generate, contributing_pr_rules [INFERRED 0.85]

## Communities (130 total, 31 thin omitted)

### Community 0 - "testing.T"
Cohesion: 0.02
Nodes (121): TestWatchMyAddress(), TestAboutTabShowsTheCreditAndTheSourceLink(), TestDialogFocusIsTrappedAndReturned(), TestMenuEntryChosenWithTheKeyboard(), TestMenusAreOperatedWithTheArrowKeys(), TestNoAccessibilityViolationsAxe(), TestSidePanelTabsAreOperatedWithTheArrowKeys(), TestRightToLeftParagraphInTheEditor() (+113 more)

### Community 1 - "ui"
Cohesion: 0.05
Nodes (20): forgetStoreMemory(), ownerList(), authorOrSomeone(), formsTab(), formsTab(), langPanel(), commentsPanel(), mentionsSection() (+12 more)

### Community 2 - "github.com/elaous/xango.Node"
Cohesion: 0.14
Nodes (21): aboutLink(), aboutPanel(), diagramAddon(), diagramEditControl(), diagramSection(), elementsSections(), lineInput(), btn() (+13 more)

### Community 3 - "go_pkg_strings"
Cohesion: 0.07
Nodes (4): TestLazyLanguagesAndRightToLeft(), TestRightToLeftInterfacePassesAxe(), TestScriptsGetAndSetTheDocument(), TestScriptsRunInASandboxAndAskForWhatTheyMayHave()

### Community 5 - "github.com/elaous/gojiberry/canvas.TextFlow"
Cohesion: 0.06
Nodes (26): goToHeading(), syncComboboxAttrs(), openSharedSelection(), findPanel(), submitNodes(), ghostOn(), outlineMover(), outlinePanel() (+18 more)

### Community 6 - "Key Enrollment Client"
Cohesion: 0.08
Nodes (13): Client, enrollmentOf(), failure(), OwnerFingerprint(), TestDirectoryClientAgainstTheDemoServer(), TestOwnerKeyEnrollmentAndSignedPublish(), TestRequireOwnerReturnsTheRowsWithErrUnenrolled(), TestRotateAndResetTheOwnerKey() (+5 more)

### Community 7 - "Encrypted Store Tests"
Cohesion: 0.14
Nodes (38): TestASeallessEnableJournalOverAnEncryptedStoreIsNotFinished(), TestRestoreRebuildsTheConfigFromAKeyThatOpensTheFiles(), TestRoomIsCountedInStorageUnitsWithAMargin(), NewPasskeyKey(), doc(), encryptedRig(), newRig(), newRigOver() (+30 more)

### Community 8 - "Fidelity & Import Report"
Cohesion: 0.06
Nodes (14): encCapacity(), encLabel(), decodePublic(), newPublic(), publicPanel(), publicStore(), setNoindex(), ReadOnly() (+6 more)

### Community 9 - "main"
Cohesion: 0.04
Nodes (35): State, mirrorComments(), commentSignature(), documentLanguageMenu(), labelCanvas(), languageMenu(), pageBase(), pageDoc() (+27 more)

### Community 10 - "Owner Keys"
Cohesion: 0.09
Nodes (20): dirErr(), seqNote(), firstOr(), signerFor(), webOwnerDelete(), keepFormKey(), loadFormKey(), ExportOwnerKey() (+12 more)

### Community 11 - "steps"
Cohesion: 0.17
Nodes (12): name, runs-on, steps, timeout-minutes, e2e, continue-on-error, id, if (+4 more)

### Community 12 - "Encryption Panel"
Cohesion: 0.16
Nodes (6): UnreadableError, AllowedEndpoint(), TestAllowedEndpoint(), EraseWordMatches(), TestEraseWordIsExact(), ownerRecord

### Community 13 - "e2e_images_test.go"
Cohesion: 0.07
Nodes (30): importMarkdown(), runCheck(), TestCheckTabFindsTableHeadersAndTypedLists(), TestCheckTabFixesAnEmptyHeading(), TestOperatorMinimumExportGate(), TestExportGate(), TestAddonsTabAndDictationOnTheDevice(), TestDraftDescriptionFromTheDescribeAddon() (+22 more)

### Community 14 - "formsPanel"
Cohesion: 0.14
Nodes (11): sealNote(), sealProps(), signerFingerprint(), formFieldOffset(), formFiller(), formKindLabel(), formProblemText(), formsMenu() (+3 more)

### Community 16 - "turnOn"
Cohesion: 0.17
Nodes (26): TestTheKeyDirectoryFromALinkIsNeverAppliedUnasked(), saveConfidential(), TestAChangedKeyListIsRefusedAtUnlock(), TestAClosedPasskeyPromptIsExplainedAndRetriedWithoutAnotherPasskey(), TestEraseTheEncryptedStore(), TestHiddenNamesAreDrawnTranslatedAndStoredInEnglish(), TestLockClosesTheOpenDocumentAndAsksAboutUnsavedEdits(), TestNoAccessibilityViolationsAxeInTheKeyDirectory() (+18 more)

### Community 17 - "Code Scanning CI"
Cohesion: 0.07
Nodes (35): name, permissions, runs-on, steps, timeout-minutes, concurrency, cancel-in-progress, group (+27 more)

### Community 18 - "e2e_ghost_test.go"
Cohesion: 0.10
Nodes (27): TestFeatureShots(), ghostText(), openGhost(), TestGhostTextEscapeAndEnter(), TestGhostTextInTheMiddleOfALine(), TestGhostTextIsAcceptedByTabAlone(), TestGhostTextIsAnnouncedPolitely(), TestGhostTextIsOffByDefault() (+19 more)

### Community 19 - "Share Panel & ACL"
Cohesion: 0.09
Nodes (16): lastUsedHere(), recoveryCheckDue(), lifeLabel(), newLinks(), personLifeLabel(), personLifeOptions(), roleLabel(), takeFragment() (+8 more)

### Community 20 - "Doc"
Cohesion: 0.12
Nodes (9): Callbacks, Doc(), picture(), shared(), watermark(), runningFooter(), runningHeader(), TestRunningHeaderDefaultText() (+1 more)

### Community 21 - "Attack Resistance Tests"
Cohesion: 0.13
Nodes (27): anchoredRig(), linkBy(), TestAConfigWithoutSealsIsRefusedWhateverItsVersion(), TestAForgedJournalCannotRekeyTheStoreToAnAttacker(), TestAJournalOnTheRealListSignedByAStrangerIsNotFinished(), TestAMissingOrCorruptConfigOverEncryptedFilesIsNotEncryptionOff(), TestAnEnableJournalOverAStoreWithOwnersIsRefused(), TestAnOldLinkIsNotReplayedAsAJournalOverALaterCopyOfTheList() (+19 more)

### Community 22 - "encstore.Store"
Cohesion: 0.05
Nodes (45): parseRecipient(), readEncConfig(), reloadEncConfig(), HasEncryptedFiles(), Inspect(), ownersHash(), signersOf(), bare (+37 more)

### Community 23 - "Security CI"
Cohesion: 0.06
Nodes (30): concurrency, cancel-in-progress, group, GOARCH, GOOS, name, runs-on, steps (+22 more)

### Community 24 - "Licences & Conduct"
Cohesion: 0.09
Nodes (30): Contributor Covenant 2.1, Contributor Covenant Code of Conduct, GNU AGPL v3, OpenDocs commercial licence, LICENSE file, NOTICE file, Commercial licence request via issue, Before you start (+22 more)

### Community 25 - "e2e_encrypt_test.go"
Cohesion: 0.27
Nodes (8): TestAnInterruptedEnableIsFinishedAfterAReload(), TestAStorageQuotaFailureLeavesTheStoreAsItWas(), TestFirstSSHUnlockOnANewBrowserAsksForTheListFingerprint(), sshKeyPair(), storedText(), TestEncryptedStore(), TestEncryptedStorePasskeyNeedsASecondKey(), TestEncryptedStoreWithAnSSHKey()

### Community 26 - "Speech Coach"
Cohesion: 0.11
Nodes (7): Tn(), newSpeech(), whisperAvailable(), lastDictation, researchState, speechHost, speechUI

### Community 27 - "Recovery Keys"
Cohesion: 0.12
Nodes (30): TestAnOlderValidConfigPutBackIsRefused(), TestHooksNameTheUnlockingKeyAndReportProgress(), TestRemovingTheKeyThatSignedTheIndexSignsItAgain(), NewRecoveryKey(), NewSSHKey(), New(), sshKeyPair(), attackerOwner() (+22 more)

### Community 28 - "T"
Cohesion: 0.07
Nodes (19): diagramKindLabel(), drawDiagram(), validSVG(), writeEncConfig(), checkPanel(), exportGate(), fixLabel(), operatorGateFloor() (+11 more)

### Community 29 - "scriptsPanel"
Cohesion: 0.18
Nodes (8): formatToolbar(), titleOf(), builtinCommands(), runScript(), sandboxPage(), scriptsPanel(), stopScript(), scriptHost

### Community 30 - "encUI"
Cohesion: 0.08
Nodes (17): lsGet(), lsSet(), newDirUI(), tokenLabel(), encSealedHint(), tErr(), newEnc(), newEncOff() (+9 more)

### Community 31 - "Prefs"
Cohesion: 0.24
Nodes (10): prefsSyncOn(), applyPrefs(), historySteps(), loadPrefs(), lowMemory(), pickPrefsFile(), rootAttrs(), setPrefs() (+2 more)

### Community 32 - "Preferences Sync"
Cohesion: 0.14
Nodes (7): fontItem(), pickFile(), prefsSyncNode(), themeItem(), storedFont, themeLibState, themeState

### Community 34 - "newSearchRig"
Cohesion: 0.18
Nodes (17): keysOf(), newSearchRig(), plan(), TestReplaceAcrossDocumentsKeepsTheOldTextAsAVersion(), TestReplaceAndUndoNeverOverwriteALaterSave(), ApplyReplace(), TestApplyReplaceLeavesUnplannedAndUnknownKeysAsConflicts(), TestApplyReplaceStopsWhenCancelled() (+9 more)

### Community 35 - "e2e_privacy_test.go"
Cohesion: 0.16
Nodes (17): contains(), openOnSettingsServer(), settingsSite(), TestAFontOfMyOwnIsKeptAndUsable(), TestPreferencesFollowThePersonWhenAsked(), TestShareAThemeAsAFile(), TestLocalLogShowsAndExportsWhatWasSent(), TestPrivacySettingsAreInThePreferencesMenu() (+9 more)

### Community 36 - "SealedVault"
Cohesion: 0.19
Nodes (15): getSealed(), KeepCorrections(), KeepSpeech(), keptSpeechEntry(), LoadCorrections(), LoadSpeech(), putSealed(), SealKey() (+7 more)

### Community 37 - "readaloud.go"
Cohesion: 0.15
Nodes (19): networkVoices(), newReader(), pauseReading(), publishRead(), readerMenu(), readErrorWords(), readMenu(), showRead() (+11 more)

### Community 38 - "Piper Voice"
Cohesion: 0.18
Nodes (5): bytesOf(), openVoiceCache(), voiceURL(), cacheStore, jsFetcher

### Community 40 - "privacyUI"
Cohesion: 0.22
Nodes (5): browserFamily(), dntOn(), newPrivacy(), tabValue(), privacyUI

### Community 41 - "Nightly CI"
Cohesion: 0.10
Nodes (20): name, runs-on, steps, timeout-minutes, jobs, full-tests, name, on (+12 more)

### Community 42 - "voicesources.go"
Cohesion: 0.24
Nodes (13): addRepositoryForm(), catalogueList(), deviceVoices(), hostOf(), listVoices(), repoSection(), saveVoiceRepos(), voiceSourcesSection() (+5 more)

### Community 43 - "Speech Handlers"
Cohesion: 0.13
Nodes (7): pickVoice(), runeIndexAt(), speechAPI(), speechSupported(), utf16Index(), webSpeech, webSpeechEngine

### Community 44 - "Switch Access"
Cohesion: 0.29
Nodes (6): dwellMillis(), scanMillis(), scanName(), setAccess(), usable(), accessUI

### Community 45 - "searchkeep_test.go"
Cohesion: 0.28
Nodes (11): keptName(), newVault(), refresh(), TestKeptIndexIsSealedAndATamperedOrForeignOneIsRebuilt(), TestKeptIndexMeansOnlyChangedDocumentsAreRead(), testKey(), TestManyChangesAreFoldedIntoANewBase(), TestNoKeyMeansNothingIsKeptOrKeptIndexServed() (+3 more)

### Community 46 - "filesworker_js.go"
Cohesion: 0.23
Nodes (3): filesReply, CallFiles(), startFilesWorker()

### Community 47 - "addons.go"
Cohesion: 0.16
Nodes (16): a(), addon(), addonInstall(), addonLabel(), addonModels(), addonRemove(), addonsPanel(), hasAddon() (+8 more)

### Community 48 - "github.com/elaous/gojiberry/e2etest.Tab"
Cohesion: 0.24
Nodes (11): submitSteps(), submitSteps(), checkLink(), newLink(), TestShareLinks(), indexLine(), sealedIndex(), searchFor() (+3 more)

### Community 49 - "pushnotify.go"
Cohesion: 0.39
Nodes (11): ensurePush(), pushFail(), pushPost(), pushRegistration(), pushResync(), pushSection(), pushServerOK(), pushSubscription() (+3 more)

### Community 50 - "Bug Report Template"
Cohesion: 0.13
Nodes (14): description, label, options, render, value, body, attributes, id (+6 more)

### Community 51 - "prefsettings.go"
Cohesion: 0.32
Nodes (12): changePrefs(), exportPrefs(), importPrefs(), onOff(), prefGroups(), prefRow(), prefsButton(), prefSettings() (+4 more)

### Community 52 - "configsync.go"
Cohesion: 0.08
Nodes (11): TestInsertAMapFromAPlusCodeAndFromAnAddress(), recordPhrase(), TestSpeechContributionIsShownConfirmedAndWithdrawable(), TestSpeechLearnsFromACorrection(), TestSpeechRecordingsAreKeptSealedAndRemoved(), TestServiceWorkerKeepsTheAppForRepeatVisits(), TestMain(), configExtra (+3 more)

### Community 54 - "searchkeep.go"
Cohesion: 0.29
Nodes (10): deltaName(), dropDeltas(), keepChange(), keepIndex(), keyTag(), openKept(), SearchKey(), TestSearchKeyIsPerPlaceAndSecret() (+2 more)

### Community 55 - "map.go"
Cohesion: 0.39
Nodes (5): mapAddressOK(), mapClients(), mapConfig(), mapForm, mapHolder

### Community 57 - "Feature Request Template"
Cohesion: 0.17
Nodes (11): description, label, body, attributes, id, type, validations, description (+3 more)

### Community 58 - "Golangci Config"
Cohesion: 0.17
Nodes (11): exclude-functions, formatters, enable, linters, default, enable, settings, run (+3 more)

### Community 59 - "locks.go"
Cohesion: 0.25
Nodes (7): documentEquations(), equationKey(), fieldKey(), imageKey(), objectKeys(), tableKey(), equationRef

### Community 60 - "prefsdata_test.go"
Cohesion: 0.31
Nodes (9): ParsePrefs(), TestDwellAndScanSettingsKeepOnlyTheirKnownSteps(), TestEncodedPrefsReadBackTheSame(), TestParsePrefsColourBlindSafeColours(), TestParsePrefsKeepsWhatIsKnownAndDropsTheRest(), TestParsePrefsLanguageThemeAndAutoClose(), TestParsePrefsRefusesWhatIsNotAPreferencesFile(), TestTextScaleFollowsTheTextSizeSetting() (+1 more)

### Community 61 - ".mirrorBlocks"
Cohesion: 0.20
Nodes (6): a11yObjects(), a11yRuns(), floatingObjects(), sameRunKind(), OrderByPosition(), PlacedBlock

### Community 62 - "PR Workflow"
Cohesion: 0.13
Nodes (14): name, runs-on, timeout-minutes, concurrency, cancel-in-progress, group, jobs, browser-smoke (+6 more)

### Community 63 - "CI Matrix Env"
Cohesion: 0.29
Nodes (12): steps, BASE, GOARCH, GOOS, steps, env, id, if (+4 more)

### Community 65 - "openSearchDB"
Cohesion: 0.42
Nodes (4): deviceSecret(), openSearchDB(), recoverTo(), idbVault

### Community 66 - "Contributing Guide"
Cohesion: 0.27
Nodes (10): Pull request checklist, make generate, make lint, make vet test, Code comment rules, Development setup, make generate, make lint (+2 more)

### Community 67 - "Plan"
Cohesion: 0.18
Nodes (10): Context for a new session, Findings behind this plan, For every pull request, Order and dependencies, Phase 0: Decide scope, Phase 2: Documentation, Phase 3: Split `cmd/opendocs`, Phase 4: Zine production features (+2 more)

### Community 68 - "Grammar & Translate"
Cohesion: 0.27
Nodes (4): generate(), llmAddon(), langState, llmGrammar

### Community 69 - "main_live.go"
Cohesion: 0.27
Nodes (6): keepToken(), keptToken(), scrubToken(), tokenKey(), TestWithoutQueryParam(), WithoutQueryParam()

### Community 71 - "pagecheck_test.go"
Cohesion: 0.24
Nodes (7): TestNetworkVoicesAreChosenOnlyOnPurpose(), TestReadingAloudMarksTheSentenceAndTheWord(), TestTheReaderVoiceIsChosenByAccentAndGender(), read(), TestBaseHrefStaysOnTheOrigin(), TestNginxSendsSecurityHeadersFromEveryLocation(), TestFloatingObjectsAreReadWhereTheyAre()

### Community 72 - "Graphify Integration"
Cohesion: 0.28
Nodes (9): graphify skill (.claude), graphify knowledge graph, graphify CLI lookup commands, graphify-out/graph.json, graphify query, path and explain, graphify-out/GRAPH_REPORT.md, graphify usage rules, graphify update command (+1 more)

### Community 73 - "readPicture"
Cohesion: 0.28
Nodes (4): installedModel(), readPicture(), u8(), jsRuntime

### Community 74 - "headerLog"
Cohesion: 0.25
Nodes (5): TestLockClearsTranslationsIssuesAndReplyDrafts(), cors(), TestLanguageTab(), TestOpenAShareLinkFromTheAddress(), headerLog

### Community 75 - "RecoverySheet"
Cohesion: 0.28
Nodes (9): printRecoverySheet(), RecoveryQR(), RecoveryFingerprint(), RecoverySheet(), gridOf(), TestRecoveryQRDrawsTheCodeOfTheKeyAndNothingElse(), TestRecoverySheetHasTheQRCodeOnlyWhenAsked(), TestRecoverySheetHoldsTheKeyAsPlainEscapedText() (+1 more)

### Community 76 - "langload.go"
Cohesion: 0.31
Nodes (6): initLocale(), setLocale(), fetchLangPack(), langCodes(), useLocale(), packError

### Community 77 - "syscall/js.Value"
Cohesion: 0.15
Nodes (9): domPosition(), mirrorPosition(), mirrorRoot(), streamRunes(), streamToDOM(), startRecorder(), playback, recorder (+1 more)

### Community 79 - "e2e_a11y_test.go"
Cohesion: 0.25
Nodes (8): itoa(), TestAccessibilityAndTranslation(), TestCheckTabListsFindingsAndGoesToThem(), TestDocumentLanguageIsInTheReadingCopyAndTheExport(), TestFontSelectorKeyboard(), TestImageDescriptionIsInTheReadingCopy(), TestScreenReaderCopyFollowsStructure(), TestSelectionLanguageReachesTheReadingCopy()

### Community 80 - "CI & Test Targets"
Cohesion: 0.32
Nodes (6): Continuous integration, Build-tag sets, Test targets, full_run(), targeted-tests.sh script, vet_e2e()

### Community 81 - "publicOffer"
Cohesion: 0.40
Nodes (3): fragmentOf(), publicOffer(), TestPublicLinkPublishesAndTheLinksOpen()

### Community 82 - "encowner_webkey.go"
Cohesion: 0.22
Nodes (5): openOwnerDB(), webOwnerImport(), webOwnerLoad(), webOwnerSave(), webKey

### Community 83 - "e2e_encrypt_attacks_test.go"
Cohesion: 0.44
Nodes (8): docsText(), editConfig(), reloadToSave(), TestAConfigWithItsSealsStrippedIsRefusedAtUnlock(), TestADeletedOrCorruptConfigIsNotEncryptionOff(), TestAForgedJournalIsRefusedInThePage(), TestAnOlderGenuineConfigPutBackIsRefusedInThePage(), TestAStaleTabLocksItselfAndRefusesToWrite()

### Community 85 - "e2e.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, jobs, name, permissions, contents, issues

### Community 86 - "tests"
Cohesion: 0.22
Nodes (9): tests, on, schedule, workflow_dispatch, cron, default, description, type (+1 more)

### Community 87 - "Dependabot"
Cohesion: 0.29
Nodes (6): interval, updates, directory, package-ecosystem, schedule, version

### Community 88 - "Workflow Step Inputs"
Cohesion: 0.29
Nodes (7): with, args, check-latest, fetch-depth, go-version, persist-credentials, version

### Community 90 - "hintControls"
Cohesion: 0.13
Nodes (12): editDiagram(), replaceDiagram(), describeAddon(), draftNote(), hintColour(), hintOn(), hintPhrase(), convertToPNG() (+4 more)

### Community 91 - "Local Translation"
Cohesion: 0.38
Nodes (3): pairModel(), translateAddon(), localTranslator

### Community 92 - "with"
Cohesion: 0.25
Nodes (8): with, check-latest, go-version, if-no-files-found, name, path, persist-credentials, retention-days

### Community 93 - "Findings"
Cohesion: 0.29
Nodes (6): 238 inferred edges on `T()` are correct, 33 weakly connected nodes are documentation, Findings, Knowledge graph findings and follow-up plan, Plan, `ui` bridges 29 communities

### Community 94 - "Issue Config"
Cohesion: 0.33
Nodes (5): blank_issues_enabled, contact_links, about, name, url

### Community 95 - "Owner Alerts"
Cohesion: 0.40
Nodes (3): alertFor(), AlertKind, ownerAlert

### Community 96 - "e2e_access_test.go"
Cohesion: 0.52
Nodes (6): openWithPrefs(), TestDwellClickActivatesAControlTheRestingPointerIsOn(), TestDwellClickIsCancelledByMovingAway(), TestDwellClickIsOffUnlessAsked(), TestSwitchScanningHandsTheKeyboardToTheDocumentAndBack(), TestSwitchScanningLightsControlsAndSpaceChoosesOne()

### Community 97 - "e2e_errors_test.go"
Cohesion: 0.52
Nodes (6): checkErrorBox(), TestALockedStoreErrorIsInWordsWithDetailsBehindADisclosure(), TestAnErrorIsTranslated(), TestAnUnknownErrorIsGenericWithDetails(), TestTheStaleTabErrorHidesTheGoText(), visible()

### Community 99 - "Lint Job"
Cohesion: 0.50
Nodes (4): lint, name, runs-on, timeout-minutes

### Community 100 - "Targeted Tests Job"
Cohesion: 0.50
Nodes (4): targeted-tests, name, runs-on, timeout-minutes

### Community 101 - "imageSearchSection"
Cohesion: 0.27
Nodes (6): pageEndpoint(), firstEnabled(), images(), imageSearchSection(), loadOperatorRepos(), imageFind

### Community 103 - "Architecture"
Cohesion: 0.33
Nodes (5): Architecture, Packages, Serving, Storage and encryption, Two WebAssembly programs

### Community 106 - "keymapkeep.go"
Cohesion: 0.47
Nodes (4): DecodeKeymap(), EncodeKeymap(), TestKeymapRefusesWhatIsNotOne(), TestKeymapRoundTripAndDefaults()

### Community 107 - "Reporting Channels"
Cohesion: 0.67
Nodes (3): Code of Conduct enforcement reporting, Private vulnerability reporting, Seven-day acknowledgement target

### Community 108 - "Browser Tests Docs"
Cohesion: 0.67
Nodes (3): Browser tests, End-to-end tests, axe-core test-only dependency

### Community 110 - "Formats and fidelity"
Cohesion: 0.40
Nodes (4): Fidelity, Formats, Formats and fidelity, Tests

### Community 112 - "e2e_folder_test.go"
Cohesion: 0.70
Nodes (4): resetFolder(), TestAFolderWhosePermissionLapsedNeedsAClick(), TestAFolderWhosePermissionLapsesDuringTheSession(), TestSavingToAChosenFolder()

### Community 118 - "env"
Cohesion: 0.40
Nodes (5): EXPERIMENTAL, GH_TOKEN, RUN_URL, TESTS, env

### Community 121 - "run"
Cohesion: 0.40
Nodes (5): run, default, description, options, type

### Community 122 - "experimental"
Cohesion: 0.50
Nodes (4): default, description, type, experimental

## Knowledge Gaps
- **29 isolated node(s):** `github.com/elaous/opendocs`, `Code of Conduct enforcement reporting`, `Seven-day acknowledgement target`, `Browser tests`, `axe-core test-only dependency` (+24 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 392 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **31 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `ui` connect `ui` to `github.com/elaous/xango.Node`, `extras.go`, `github.com/elaous/gojiberry/canvas.TextFlow`, `Encrypted Store Tests`, `Fidelity & Import Report`, `main`, `formsPanel`, `Share Panel & ACL`, `Speech Coach`, `T`, `scriptsPanel`, `encUI`, `Prefs`, `Preferences Sync`, `newSearchRig`, `readaloud.go`, `Script Formatting`, `privacyUI`, `voicesources.go`, `addons.go`, `pushnotify.go`, `prefsettings.go`, `configsync.go`, `map.go`, `locks.go`, `.mirrorBlocks`, `Spell & Find`, `Grammar & Translate`, `readPicture`, `Console`, `hintControls`, `Findings`, `imageSearchSection`, `Reference Styles`?**
  _High betweenness centrality (0.127) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `ui` (e.g. with `Plan` and ``ui` bridges 29 communities`) actually correct?**
  _`ui` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/elaous/opendocs`, `Code of Conduct enforcement reporting`, `Seven-day acknowledgement target` to the rest of the system?**
  _29 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.01971677559912854 - nodes in this community are weakly interconnected._
- **Why does `T()` connect `T` to `ui`, `github.com/elaous/xango.Node`, `extras.go`, `github.com/elaous/gojiberry/canvas.TextFlow`, `Fidelity & Import Report`, `main`, `Owner Keys`, `formsPanel`, `Share Panel & ACL`, `Speech Coach`, `scriptsPanel`, `encUI`, `Prefs`, `Preferences Sync`, `readaloud.go`, `privacyUI`, `voicesources.go`, `addons.go`, `pushnotify.go`, `prefsettings.go`, `locks.go`, `.mirrorBlocks`, `readPicture`, `RecoverySheet`, `hintControls`, `Findings`, `Owner Alerts`, `imageSearchSection`?**
  _High betweenness centrality (0.081) - this node is a cross-community bridge._
- **Are the 240 inferred relationships involving `T()` (e.g. with `aboutPanel()` and `addonLabel()`) actually correct?**
  _`T()` has 240 INFERRED edges - model-reasoned connections that need verification._
- **Should `ui` be split into smaller, more focused modules?**
  _Cohesion score 0.047339593114241005 - nodes in this community are weakly interconnected._