# Graph Report - opendocs  (2026-12-07)

## Corpus Check
- 243 files · ~232,262 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 9 file(s) not represented in the graph (top: (none) 7, .xg 1, .conf 1)

## Summary
- 2381 nodes · 7575 edges · 121 communities (95 shown, 26 thin omitted)
- Extraction: 75% EXTRACTED · 25% INFERRED · 0% AMBIGUOUS · INFERRED: 1905 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Community Hubs (Navigation)
- E2E Browser Tests
- Language & Menus UI
- About & Addons Panels
- Directory Client & E2E
- Away/Extras/Fidelity
- Editor Navigation JS
- Key Enrollment Client
- Encrypted Store Tests
- Fidelity & Import Report
- Document Rendering
- Owner Keys
- E2E Report Workflow
- Encryption Panel
- A11y Check Tests
- Forms & Equations
- Diagrams & Addons
- Owner Pins & Lookup
- Code Scanning CI
- Ghost Text
- Share Panel & ACL
- Owner Management
- Attack Resistance Tests
- Store Anchoring
- Security CI
- Licences & Conduct
- Encryption Config Binding
- Speech Coach
- Recovery Keys
- Accessibility Export Gate
- Canvas Commands
- Web Owner Keys
- Key Directory Tests
- Preferences Sync
- Faulty Storage Healing
- Doc Saving & Search
- Config Sync Tests
- Speech Vault
- Read-Aloud Player
- Piper Voice
- Script Formatting
- Recovery Check Telemetry
- Nightly CI
- Voice Engines
- Speech Handlers
- Switch Access
- Owner Hashing
- Pending Seals
- Addon Install
- Forms & Links Tests
- Encrypted Store Setup
- Bug Report Template
- Prefs Settings
- Config Sync & Fonts
- Anchored Bindings
- Doc Search Index
- Map Insertion
- Front Store
- Feature Request Template
- Golangci Config
- Prefs Encoding
- Speech Keep Tests
- A11y Objects
- PR Workflow
- CI Matrix Env
- Spell & Find
- IndexedDB Vault
- Contributing Guide
- A11y Translation Tests
- Grammar & Translate
- Media Captions
- Index Page & Wasm Loader
- Prefs Application
- Graphify Integration
- Config Tamper Tests
- Share Link Tests
- Encrypt Lifecycle Tests
- Locale Loading
- Piper Playback
- HTTP Transport
- A11y Mirror
- CI & Test Targets
- Public Link Tests
- Web Key Import
- Files Worker
- Console
- Access Tests
- Error Display Tests
- Dependabot
- Workflow Step Inputs
- CRDT Queue
- Image Hints
- Local Translation
- Push Notifications
- Log Key Fingerprints
- Issue Config
- Owner Alerts
- Folder Tests
- Endpoint Policy
- A11y Runs
- Lint Job
- Targeted Tests Job
- Image Repos
- Person Links
- Memory Vault
- Server Client
- Shown Errors
- Policy Tests
- Reporting Channels
- Browser Tests Docs
- No-Room Error
- Files Worker JS
- Reference Styles
- Conduct Enforcement
- Commercial Licence
- Opendocs Module
- Build Targets
- README
- Vulnerability Report
- Supported Versions

## God Nodes (most connected - your core abstractions)
1. `ui` - 285 edges
2. `T()` - 252 edges
3. `main()` - 115 edges
4. `Store` - 89 edges
5. `btn()` - 62 edges
6. `dirUI` - 56 edges
7. `State` - 50 edges
8. `Owner` - 49 edges
9. `para()` - 48 edges
10. `encUI` - 42 edges

## Surprising Connections (you probably didn't know these)
- `TestNoAccessibilityViolationsAxeInTheKeyDirectory()` --calls--> `GenerateOwnerKey()`  [EXTRACTED]
  e2e_encrypt_keys_test.go → dirclient/dirclient.go
- `TestConfirmAnotherPersonsOwnerKey()` --calls--> `GenerateOwnerKey()`  [EXTRACTED]
  e2e_encrypt_owner_keys_test.go → dirclient/dirclient.go
- `TestOwnerKeyForMyDirectoryEntry()` --calls--> `GenerateOwnerKey()`  [EXTRACTED]
  e2e_encrypt_owner_keys_test.go → dirclient/dirclient.go
- `TestWatchNamesAResetOfTheOwnerKeyOnThePage()` --calls--> `GenerateOwnerKey()`  [EXTRACTED]
  e2e_encrypt_owner_keys_test.go → dirclient/dirclient.go
- `TestOwnerKeyForMyDirectoryEntry()` --calls--> `ExportOwnerKey()`  [EXTRACTED]
  e2e_encrypt_owner_keys_test.go → dirclient/dirclient.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **graphify usage rules** — claude_graphify_rules, claude_graphify_graph_json, claude_graphify_cli, claude_graphify_wiki_index, claude_graphify_report [EXTRACTED 1.00]
- **Pull request quality gate** — _github_pull_request_template_checklist, _github_pull_request_template_make_vet_test, _github_pull_request_template_make_lint, _github_pull_request_template_make_generate, contributing_pr_rules [INFERRED 0.85]
- **Dual licence framework** — commercial_agpl_v3, commercial_licence, contributing_licence_of_contributions, readme_licence, third_party_notices_inventory [INFERRED 0.85]

## Communities (121 total, 26 thin omitted)

### Community 0 - "E2E Browser Tests"
Cohesion: 0.02
Nodes (116): TestWatchMyAddress(), TestAboutTabShowsTheCreditAndTheSourceLink(), TestDialogFocusIsTrappedAndReturned(), TestMenuEntryChosenWithTheKeyboard(), TestMenusAreOperatedWithTheArrowKeys(), TestNoAccessibilityViolationsAxe(), TestSidePanelTabsAreOperatedWithTheArrowKeys(), TestRightToLeftParagraphInTheEditor() (+108 more)

### Community 1 - "Language & Menus UI"
Cohesion: 0.04
Nodes (26): forgetStoreMemory(), documentLanguageMenu(), labelCanvas(), languageMenu(), selectedText(), selectionLanguageMenu(), formsTab(), formsMenuItem() (+18 more)

### Community 2 - "About & Addons Panels"
Cohesion: 0.09
Nodes (41): aboutLink(), aboutPanel(), addonLabel(), addonsPanel(), installedModel(), diagramAddon(), diagramEditControl(), diagramKindLabel() (+33 more)

### Community 4 - "Away/Extras/Fidelity"
Cohesion: 0.06
Nodes (9): pageEndpoint(), imageMime(), hubURL(), fontKeys(), commentSeen, elementsForm, tableStyleForm, dictionaryServer() (+1 more)

### Community 5 - "Editor Navigation JS"
Cohesion: 0.05
Nodes (25): goToHeading(), mirrorComments(), syncComboboxAttrs(), replaceDiagram(), openSharedSelection(), findPanel(), submitNodes(), ghostOn() (+17 more)

### Community 6 - "Key Enrollment Client"
Cohesion: 0.10
Nodes (14): Client, enrollmentOf(), failure(), OwnerFingerprint(), TestDirectoryClientAgainstTheDemoServer(), TestOwnerKeyEnrollmentAndSignedPublish(), TestRequireOwnerReturnsTheRowsWithErrUnenrolled(), TestRotateAndResetTheOwnerKey() (+6 more)

### Community 7 - "Encrypted Store Tests"
Cohesion: 0.11
Nodes (48): TestAStaleTabCannotOverwriteKeyChangesMadeInAnother(), TestRestoreRebuildsTheConfigFromAKeyThatOpensTheFiles(), TestRoomIsCountedInStorageUnitsWithAMargin(), NewSSHKey(), doc(), encryptedRig(), newRig(), newRigOver() (+40 more)

### Community 8 - "Fidelity & Import Report"
Cohesion: 0.07
Nodes (11): fidelityReport(), TestFidelityStateChoosesAFormatOnOfferAndReportsIt(), TestImportReportIsKeptWithTheDocument(), lastTarget(), fidelityState, folderState, publicUI, decodePublic() (+3 more)

### Community 9 - "Document Rendering"
Cohesion: 0.06
Nodes (17): Doc(), picture(), shared(), watermark(), commentSignature(), readTime(), statsPanel(), statsState() (+9 more)

### Community 10 - "Owner Keys"
Cohesion: 0.13
Nodes (15): ExportOwnerKey(), GenerateOwnerKey(), TestOwnerMarksOfOtherPeoplesRows(), TestWatchNamesAResetOfTheOwnerKey(), TestOwnerKeyKeptAsTextIsMovedOutOfReach(), dirErr(), firstOr(), signerFor() (+7 more)

### Community 11 - "E2E Report Workflow"
Cohesion: 0.05
Nodes (38): main(), concurrency, cancel-in-progress, group, name, runs-on, steps, timeout-minutes (+30 more)

### Community 12 - "Encryption Panel"
Cohesion: 0.22
Nodes (3): checkStyle(), UnreadableError, rememberTarget()

### Community 13 - "A11y Check Tests"
Cohesion: 0.07
Nodes (28): importMarkdown(), runCheck(), TestCheckTabFindsTableHeadersAndTypedLists(), TestCheckTabFixesAnEmptyHeading(), TestOperatorMinimumExportGate(), TestAddonsTabAndDictationOnTheDevice(), TestDraftDescriptionFromTheDescribeAddon(), TestDrawADiagramWithTheDiagramAddon() (+20 more)

### Community 14 - "Forms & Equations"
Cohesion: 0.10
Nodes (19): documentEquations(), sealNote(), sealProps(), formFieldOffset(), formFiller(), formKindLabel(), formProblemText(), formsMenu() (+11 more)

### Community 15 - "Diagrams & Addons"
Cohesion: 0.10
Nodes (8): nonEmpty(), drawDiagram(), validSVG(), signerFingerprint(), addonsModel, ensurePush(), pushServerOK(), pushSupported()

### Community 16 - "Owner Pins & Lookup"
Cohesion: 0.08
Nodes (10): OwnerPubFingerprint(), Key, OwnerState, seqNote(), tErr(), newEncOff(), recipientRows(), FirstUseError (+2 more)

### Community 17 - "Code Scanning CI"
Cohesion: 0.07
Nodes (35): name, permissions, runs-on, steps, timeout-minutes, concurrency, cancel-in-progress, group (+27 more)

### Community 18 - "Ghost Text"
Cohesion: 0.11
Nodes (26): ghostText(), openGhost(), TestGhostTextEscapeAndEnter(), TestGhostTextInTheMiddleOfALine(), TestGhostTextIsAcceptedByTabAlone(), TestGhostTextIsAnnouncedPolitely(), TestGhostTextIsOffByDefault(), TestFloatingNoteIsReadWhereItIsOnTheSheet() (+18 more)

### Community 19 - "Share Panel & ACL"
Cohesion: 0.11
Nodes (11): pageBase(), pageDoc(), sharePanel(), shareParams(), lifeLabel(), newLinks(), roleLabel(), when() (+3 more)

### Community 20 - "Owner Management"
Cohesion: 0.10
Nodes (4): parseRecipient(), Options, checkNew(), recoverable()

### Community 21 - "Attack Resistance Tests"
Cohesion: 0.16
Nodes (27): anchoredRig(), linkBy(), TestAConfigWithoutSealsIsRefusedWhateverItsVersion(), TestAForgedJournalCannotRekeyTheStoreToAnAttacker(), TestAJournalOnTheRealListSignedByAStrangerIsNotFinished(), TestAMissingOrCorruptConfigOverEncryptedFilesIsNotEncryptionOff(), TestAnEnableJournalOverAStoreWithOwnersIsRefused(), TestAnOlderValidConfigPutBackIsRefused() (+19 more)

### Community 22 - "Store Anchoring"
Cohesion: 0.13
Nodes (4): sameConfig(), held, Store, Unlocked

### Community 23 - "Security CI"
Cohesion: 0.06
Nodes (30): concurrency, cancel-in-progress, group, GOARCH, GOOS, name, runs-on, steps (+22 more)

### Community 24 - "Licences & Conduct"
Cohesion: 0.09
Nodes (30): Contributor Covenant 2.1, Contributor Covenant Code of Conduct, GNU AGPL v3, OpenDocs commercial licence, LICENSE file, NOTICE file, Commercial licence request via issue, Before you start (+22 more)

### Community 25 - "Encryption Config Binding"
Cohesion: 0.18
Nodes (22): readEncConfig(), reloadEncConfig(), bindingFor(), hasOwnerKey(), hasSigner(), journalLink(), linkMessage(), linkMessageN() (+14 more)

### Community 26 - "Speech Coach"
Cohesion: 0.12
Nodes (7): Tn(), lastDictation, researchState, speechHost, speechUI, newSpeech(), whisperAvailable()

### Community 27 - "Recovery Keys"
Cohesion: 0.11
Nodes (27): printRecoverySheet(), TestHooksNameTheUnlockingKeyAndReportProgress(), TestRemovingTheKeyThatSignedTheIndexSignsItAgain(), NewRecoveryKey(), ParseKeyList(), RecoveryQR(), RecoveryFingerprint(), RecoverySheet() (+19 more)

### Community 28 - "Accessibility Export Gate"
Cohesion: 0.09
Nodes (8): authorOrSomeone(), checkPanel(), exportGate(), fixLabel(), operatorGateFloor(), safeMediaURL(), checkState, sampleLabel()

### Community 29 - "Canvas Commands"
Cohesion: 0.11
Nodes (14): formatToolbar(), decodeKeymap(), encodeKeymap(), TestKeymapRefusesWhatIsNotOne(), TestKeymapRoundTripAndDefaults(), resetBinding(), titleOf(), builtinCommands() (+6 more)

### Community 30 - "Web Owner Keys"
Cohesion: 0.15
Nodes (11): ImportOwnerKey(), lsGet(), lsSet(), newDirUI(), tokenLabel(), webOwnerLoad(), chosenServerStore(), useServerScope() (+3 more)

### Community 31 - "Key Directory Tests"
Cohesion: 0.16
Nodes (27): TestTheKeyDirectoryFromALinkIsNeverAppliedUnasked(), saveConfidential(), TestAChangedKeyListIsRefusedAtUnlock(), TestAClosedPasskeyPromptIsExplainedAndRetriedWithoutAnotherPasskey(), TestEraseTheEncryptedStore(), TestHiddenNamesAreDrawnTranslatedAndStoredInEnglish(), TestLockClosesTheOpenDocumentAndAsksAboutUnsavedEdits(), TestNoAccessibilityViolationsAxeInTheKeyDirectory() (+19 more)

### Community 32 - "Preferences Sync"
Cohesion: 0.15
Nodes (6): pickFile(), prefsSyncNode(), prefsSyncOn(), themeLibState, themeState, themePanel()

### Community 33 - "Faulty Storage Healing"
Cohesion: 0.11
Nodes (4): faultyRaw, origFile, recorder, lapseAdapter

### Community 34 - "Doc Saving & Search"
Cohesion: 0.19
Nodes (18): countingAdapter, replacedDoc, rig, keysOf(), newSearchRig(), newVault(), plan(), refresh() (+10 more)

### Community 35 - "Config Sync Tests"
Cohesion: 0.16
Nodes (17): contains(), openOnSettingsServer(), settingsSite(), TestAFontOfMyOwnIsKeptAndUsable(), TestPreferencesFollowThePersonWhenAsked(), TestShareAThemeAsAFile(), TestLocalLogShowsAndExportsWhatWasSent(), TestPrivacySettingsAreInThePreferencesMenu() (+9 more)

### Community 36 - "Speech Vault"
Cohesion: 0.18
Nodes (15): sealedVault, speechVault, getSealed(), keepCorrections(), keepSpeech(), keptSpeechEntry(), loadCorrections(), loadSpeech() (+7 more)

### Community 37 - "Read-Aloud Player"
Cohesion: 0.15
Nodes (19): readerSet, networkVoices(), newReader(), pauseReading(), publishRead(), readerMenu(), readErrorWords(), readMenu() (+11 more)

### Community 38 - "Piper Voice"
Cohesion: 0.13
Nodes (7): cacheStore, jsFetcher, jsRuntime, bytesOf(), openVoiceCache(), u8(), voiceURL()

### Community 40 - "Recovery Check Telemetry"
Cohesion: 0.12
Nodes (11): lastUsedHere(), recoveryCheckDue(), CheckDue(), TestCheckDue(), privacyUI, publicSaved, browserFamily(), dntOn() (+3 more)

### Community 41 - "Nightly CI"
Cohesion: 0.10
Nodes (20): name, runs-on, steps, timeout-minutes, jobs, full-tests, name, on (+12 more)

### Community 42 - "Voice Engines"
Cohesion: 0.24
Nodes (13): voiceRepo, addRepositoryForm(), catalogueList(), deviceVoices(), hostOf(), listVoices(), repoSection(), saveVoiceRepos() (+5 more)

### Community 43 - "Speech Handlers"
Cohesion: 0.13
Nodes (7): webSpeech, webSpeechEngine, pickVoice(), runeIndexAt(), speechAPI(), speechSupported(), utf16Index()

### Community 44 - "Switch Access"
Cohesion: 0.29
Nodes (6): dwellMillis(), scanMillis(), scanName(), setAccess(), usable(), accessUI

### Community 45 - "Owner Hashing"
Cohesion: 0.22
Nodes (9): ownersHash(), signersOf(), PublicOf(), parseOwner(), parseOwners(), ShortCode(), Owner, signerPubs() (+1 more)

### Community 46 - "Pending Seals"
Cohesion: 0.26
Nodes (6): pendingSeals(), versionFor(), change, cloneConfig(), frameSigner(), keeper()

### Community 47 - "Addon Install"
Cohesion: 0.16
Nodes (12): a(), addon(), addonInstall(), addonModels(), addonRemove(), hasAddon(), ocrAddon(), localWhisper (+4 more)

### Community 48 - "Forms & Links Tests"
Cohesion: 0.24
Nodes (11): submitSteps(), submitSteps(), checkLink(), newLink(), TestShareLinks(), indexLine(), sealedIndex(), searchFor() (+3 more)

### Community 49 - "Encrypted Store Setup"
Cohesion: 0.18
Nodes (12): encSealedHint(), newEnc(), newEncStore(), encCapacity(), encLabel(), HasEncryptedFiles(), Inspect(), ReadOnly() (+4 more)

### Community 50 - "Bug Report Template"
Cohesion: 0.13
Nodes (14): description, label, options, render, value, body, attributes, id (+6 more)

### Community 51 - "Prefs Settings"
Cohesion: 0.29
Nodes (13): choice, setting, pickPrefsFile(), changePrefs(), exportPrefs(), importPrefs(), onOff(), prefGroups() (+5 more)

### Community 52 - "Config Sync & Fonts"
Cohesion: 0.16
Nodes (6): fontItem(), configExtra, fontDraft, shareIncoming, storedFont, themeItem()

### Community 54 - "Doc Search Index"
Cohesion: 0.37
Nodes (9): indexCache, kept, deltaName(), dropDeltas(), keepChange(), keepIndex(), keptName(), keyTag() (+1 more)

### Community 55 - "Map Insertion"
Cohesion: 0.21
Nodes (6): TestInsertAMapFromAPlusCodeAndFromAnAddress(), mapAddressOK(), mapClients(), mapConfig(), mapForm, mapHolder

### Community 57 - "Feature Request Template"
Cohesion: 0.17
Nodes (11): description, label, body, attributes, id, type, validations, description (+3 more)

### Community 58 - "Golangci Config"
Cohesion: 0.17
Nodes (11): exclude-functions, formatters, enable, linters, default, enable, settings, run (+3 more)

### Community 59 - "Prefs Encoding"
Cohesion: 0.29
Nodes (10): encodePrefs(), parsePrefs(), TestDwellAndScanSettingsKeepOnlyTheirKnownSteps(), TestEncodedPrefsReadBackTheSame(), TestParsePrefsColourBlindSafeColours(), TestParsePrefsKeepsWhatIsKnownAndDropsTheRest(), TestParsePrefsLanguageThemeAndAutoClose(), TestParsePrefsRefusesWhatIsNotAPreferencesFile() (+2 more)

### Community 60 - "Speech Keep Tests"
Cohesion: 0.22
Nodes (4): recordPhrase(), TestSpeechContributionIsShownConfirmedAndWithdrawable(), TestSpeechRecordingsAreKeptSealedAndRemoved(), sendError

### Community 61 - "A11y Objects"
Cohesion: 0.29
Nodes (5): a11yObjects(), floatingObjects(), placedBlock, orderByPosition(), TestFloatingObjectsAreReadWhereTheyAre()

### Community 62 - "PR Workflow"
Cohesion: 0.18
Nodes (10): concurrency, cancel-in-progress, group, jobs, name, on, pull_request, permissions (+2 more)

### Community 63 - "CI Matrix Env"
Cohesion: 0.24
Nodes (11): BASE, GOARCH, GOOS, steps, env, id, if, name (+3 more)

### Community 64 - "Spell & Find"
Cohesion: 0.18
Nodes (3): findState, searchAll, spellState

### Community 65 - "IndexedDB Vault"
Cohesion: 0.31
Nodes (6): idbVault, searchKey(), TestSearchKeyIsPerPlaceAndSecret(), deviceSecret(), openSearchDB(), recoverTo()

### Community 66 - "Contributing Guide"
Cohesion: 0.27
Nodes (10): Pull request checklist, make generate, make lint, make vet test, Code comment rules, Development setup, make generate, make lint (+2 more)

### Community 67 - "A11y Translation Tests"
Cohesion: 0.22
Nodes (9): itoa(), TestAccessibilityAndTranslation(), TestCheckTabListsFindingsAndGoesToThem(), TestDocumentLanguageIsInTheReadingCopyAndTheExport(), TestExportGate(), TestFontSelectorKeyboard(), TestImageDescriptionIsInTheReadingCopy(), TestScreenReaderCopyFollowsStructure() (+1 more)

### Community 68 - "Grammar & Translate"
Cohesion: 0.27
Nodes (4): generate(), llmAddon(), langState, llmGrammar

### Community 69 - "Media Captions"
Cohesion: 0.33
Nodes (6): documentMedia(), mediaErrors(), mediaItem(), syncMediaMarks(), mediaForm, mediaRef

### Community 70 - "Index Page & Wasm Loader"
Cohesion: 0.20
Nodes (10): docs/accessibility-testing.md, Base href fallback script, Crash codes, gojiberry-min-export-gate meta, OpenDocs index.html page, main.wasm loader, Service worker registration, wasm_exec.js script tag (+2 more)

### Community 71 - "Prefs Application"
Cohesion: 0.40
Nodes (6): prefs, applyPrefs(), historySteps(), loadPrefs(), lowMemory(), setPrefs()

### Community 72 - "Graphify Integration"
Cohesion: 0.28
Nodes (9): graphify skill (.claude), graphify knowledge graph, graphify CLI lookup commands, graphify-out/graph.json, graphify query, path and explain, graphify-out/GRAPH_REPORT.md, graphify usage rules, graphify update command (+1 more)

### Community 73 - "Config Tamper Tests"
Cohesion: 0.44
Nodes (8): docsText(), editConfig(), reloadToSave(), TestAConfigWithItsSealsStrippedIsRefusedAtUnlock(), TestADeletedOrCorruptConfigIsNotEncryptionOff(), TestAForgedJournalIsRefusedInThePage(), TestAnOlderGenuineConfigPutBackIsRefusedInThePage(), TestAStaleTabLocksItselfAndRefusesToWrite()

### Community 74 - "Share Link Tests"
Cohesion: 0.25
Nodes (5): TestLockClearsTranslationsIssuesAndReplyDrafts(), cors(), TestLanguageTab(), TestOpenAShareLinkFromTheAddress(), headerLog

### Community 75 - "Encrypt Lifecycle Tests"
Cohesion: 0.36
Nodes (7): TestAnInterruptedEnableIsFinishedAfterAReload(), TestAStorageQuotaFailureLeavesTheStoreAsItWas(), TestFirstSSHUnlockOnANewBrowserAsksForTheListFingerprint(), sshKeyPair(), storedText(), TestEncryptedStore(), TestEncryptedStoreWithAnSSHKey()

### Community 76 - "Locale Loading"
Cohesion: 0.31
Nodes (6): initLocale(), setLocale(), fetchLangPack(), langCodes(), useLocale(), packError

### Community 79 - "A11y Mirror"
Cohesion: 0.54
Nodes (5): domPosition(), mirrorPosition(), mirrorRoot(), streamRunes(), streamToDOM()

### Community 80 - "CI & Test Targets"
Cohesion: 0.32
Nodes (6): Continuous integration, Build-tag sets, Test targets, full_run(), targeted-tests.sh script, vet_e2e()

### Community 81 - "Public Link Tests"
Cohesion: 0.32
Nodes (3): fragmentOf(), publicOffer(), TestPublicLinkPublishesAndTheLinksOpen()

### Community 83 - "Files Worker"
Cohesion: 0.29
Nodes (5): callFiles(), startFilesWorker(), filesReply, recorder, startRecorder()

### Community 85 - "Access Tests"
Cohesion: 0.52
Nodes (6): openWithPrefs(), TestDwellClickActivatesAControlTheRestingPointerIsOn(), TestDwellClickIsCancelledByMovingAway(), TestDwellClickIsOffUnlessAsked(), TestSwitchScanningHandsTheKeyboardToTheDocumentAndBack(), TestSwitchScanningLightsControlsAndSpaceChoosesOne()

### Community 86 - "Error Display Tests"
Cohesion: 0.52
Nodes (6): checkErrorBox(), TestALockedStoreErrorIsInWordsWithDetailsBehindADisclosure(), TestAnErrorIsTranslated(), TestAnUnknownErrorIsGenericWithDetails(), TestTheStaleTabErrorHidesTheGoText(), visible()

### Community 87 - "Dependabot"
Cohesion: 0.29
Nodes (6): interval, updates, directory, package-ecosystem, schedule, version

### Community 88 - "Workflow Step Inputs"
Cohesion: 0.29
Nodes (7): with, args, check-latest, fetch-depth, go-version, persist-credentials, version

### Community 90 - "Image Hints"
Cohesion: 0.33
Nodes (4): describeAddon(), hintColour(), hintOn(), hintPhrase()

### Community 91 - "Local Translation"
Cohesion: 0.38
Nodes (3): localTranslator, pairModel(), translateAddon()

### Community 92 - "Push Notifications"
Cohesion: 0.38
Nodes (7): pushFail(), pushPost(), pushRegistration(), pushResync(), pushSubscription(), turnOffPush(), turnOnPush()

### Community 93 - "Log Key Fingerprints"
Cohesion: 0.40
Nodes (3): LogKeyFingerprint(), NormalizeFingerprint(), TestLogKeyFingerprintsAreComparable()

### Community 94 - "Issue Config"
Cohesion: 0.33
Nodes (5): blank_issues_enabled, contact_links, about, name, url

### Community 95 - "Owner Alerts"
Cohesion: 0.40
Nodes (4): Alert, AlertKind, alertFor(), ownerAlert

### Community 96 - "Folder Tests"
Cohesion: 0.70
Nodes (4): resetFolder(), TestAFolderWhosePermissionLapsedNeedsAClick(), TestAFolderWhosePermissionLapsesDuringTheSession(), TestSavingToAChosenFolder()

### Community 99 - "Lint Job"
Cohesion: 0.50
Nodes (4): lint, name, runs-on, timeout-minutes

### Community 100 - "Targeted Tests Job"
Cohesion: 0.50
Nodes (4): targeted-tests, name, runs-on, timeout-minutes

### Community 101 - "Image Repos"
Cohesion: 0.67
Nodes (3): firstEnabled(), images(), loadOperatorRepos()

### Community 102 - "Person Links"
Cohesion: 0.67
Nodes (3): personLifeLabel(), personLifeOptions(), takeFragment()

### Community 106 - "Policy Tests"
Cohesion: 0.50
Nodes (3): eraseWordMatches(), TestCheckDirURL(), TestEraseWordIsExact()

### Community 107 - "Reporting Channels"
Cohesion: 0.67
Nodes (3): Code of Conduct enforcement reporting, Private vulnerability reporting, Seven-day acknowledgement target

### Community 108 - "Browser Tests Docs"
Cohesion: 0.67
Nodes (3): Browser tests, End-to-end tests, axe-core test-only dependency

## Knowledge Gaps
- **33 isolated node(s):** `github.com/elaous/opendocs`, `graphify skill (.claude)`, `graphify CLI lookup commands`, `graphify query, path and explain`, `graphify-out/wiki/index.md` (+28 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 352 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **26 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `ui` connect `Language & Menus UI` to `About & Addons Panels`, `Away/Extras/Fidelity`, `Editor Navigation JS`, `Encrypted Store Tests`, `Fidelity & Import Report`, `Document Rendering`, `Forms & Equations`, `Owner Pins & Lookup`, `Share Panel & ACL`, `Owner Management`, `Speech Coach`, `Accessibility Export Gate`, `Canvas Commands`, `Preferences Sync`, `Speech Vault`, `Read-Aloud Player`, `Script Formatting`, `Recovery Check Telemetry`, `Voice Engines`, `Prefs Settings`, `Config Sync & Fonts`, `Map Insertion`, `A11y Objects`, `Spell & Find`, `IndexedDB Vault`, `Grammar & Translate`, `Media Captions`, `Console`, `Reference Styles`?**
  _High betweenness centrality (0.134) - this node is a cross-community bridge._
- **Are the 238 inferred relationships involving `T()` (e.g. with `aboutPanel()` and `addonLabel()`) actually correct?**
  _`T()` has 238 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/elaous/opendocs`, `graphify skill (.claude)`, `graphify CLI lookup commands` to the rest of the system?**
  _33 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `E2E Browser Tests` be split into smaller, more focused modules?**
  _Cohesion score 0.020348837209302327 - nodes in this community are weakly interconnected._
- **Why does `T()` connect `About & Addons Panels` to `Language & Menus UI`, `Away/Extras/Fidelity`, `Editor Navigation JS`, `Fidelity & Import Report`, `Document Rendering`, `Owner Keys`, `Forms & Equations`, `Diagrams & Addons`, `Owner Pins & Lookup`, `Share Panel & ACL`, `Owner Management`, `Attack Resistance Tests`, `Speech Coach`, `Recovery Keys`, `Accessibility Export Gate`, `Canvas Commands`, `Web Owner Keys`, `Preferences Sync`, `Speech Vault`, `Read-Aloud Player`, `Recovery Check Telemetry`, `Voice Engines`, `Encrypted Store Setup`, `Prefs Settings`, `A11y Objects`, `Image Hints`, `Push Notifications`, `Log Key Fingerprints`, `Owner Alerts`, `Person Links`?**
  _High betweenness centrality (0.084) - this node is a cross-community bridge._
- **Should `Language & Menus UI` be split into smaller, more focused modules?**
  _Cohesion score 0.040807560137457045 - nodes in this community are weakly interconnected._
- **Why does `Store` connect `Store Anchoring` to `Piper Voice`, `Encrypted Store Tests`, `Encryption Panel`, `Owner Hashing`, `Pending Seals`, `Owner Pins & Lookup`, `Encrypted Store Setup`, `Owner Management`, `Anchored Bindings`, `Attack Resistance Tests`, `Front Store`, `Encryption Config Binding`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._