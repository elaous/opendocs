# Graph Report - opendocs  (2026-12-20)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 2966 nodes · 9472 edges · 158 communities (122 shown, 36 thin omitted)
- Extraction: 79% EXTRACTED · 21% INFERRED · 0% AMBIGUOUS · INFERRED: 2024 edges (avg confidence: 0.86)
- Token cost: 96,670 input · 1,969 output

## Graph Freshness
- Built from commit: `9343142c`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- End-to-End Feature Tests
- UI Feature Panels
- About and Settings Panels
- E2E Test Suite Files
- Editor Core Modules
- Editor Side Panels
- Directory Client
- Encrypted Store Tests
- Public Document Panel
- Language and Stats Menus
- Owner Key Storage
- Workflow Step Fields
- Encryption and Search UI
- Accessibility E2E Tests
- Form Fields
- Local Model Aliases
- Encryption Key E2E Tests
- Code Scanning Workflow
- Ghost Text Tests
- Link and ACL State
- Editor State and Callbacks
- Encryption Attack Tests
- Owner Key Binding
- Security Workflow
- Licensing and Community
- Encrypted Store E2E
- Print Layout and Locale
- Owner Transaction Tests
- Accessibility Check Gate
- Scripts and Commands
- Encryption Setup Flow
- Preferences Loading
- Themes and Library
- Config Host Storage
- Doc Search and Speech
- Privacy Telemetry Tests
- Zine Imposition Export
- Read Aloud Player
- Piper Voice Bytes
- Script Document Format
- Privacy UI
- Nightly Workflow
- Directory Owner Enrollment
- Read Aloud Host
- Accessibility Switch Scanning
- Encrypted Host Config
- Server Sync and Migration
- Addons Management
- Links and Search Tests
- Push Notifications
- Bug Report Template
- Preference Settings
- Pages Deploy Workflow
- Age Encryption Bindings
- Collaboration Notices
- Map Geocoding
- Key Store Management
- Feature Request Template
- Lint Configuration
- Equation Objects
- Prefs Parsing Tests
- Accessibility Run Segments
- PR Workflow
- Workflow Steps
- Encryption Disable and Scope
- Fidelity and Save Choice
- Contribution Guidelines
- Refactor Plan
- Language and Translation Help
- Folder Save Target
- Root Project Files
- CSP and Read Marks
- Graphify Skill Docs
- Encryption Config Lifecycle
- HTTP Handlers and Tests
- Recovery Sheet
- Locale Catalog
- Accessibility DOM Mirror
- Share Link UI
- Sandbox and Offline Tests
- CI Targeted Testing
- Public Link Publishing
- Directory Pin Owners
- Encryption Attack E2E
- Console Session
- E2E Workflow
- Scheduled Workflow Inputs
- Dependabot Config
- Workflow Action Inputs
- Local Queue CRDT
- Diagram and Addon Editing
- Export and Check Tests
- Workflow Step Settings
- Graph Findings Plan
- Issue Template Config
- Directory Alerts and Pins
- Accessibility E2E Tests
- Error Display E2E Tests
- Repository Review Findings
- Lint Job
- Targeted Tests Job
- Image Repos and Tokens
- E2E Report Script
- Architecture Overview
- Command Split Docs
- Outline and Media
- Audio Playback
- Security Reporting Policy
- Browser E2E Testing
- No Room Error
- Export Formats Fidelity
- CSP Design Doc
- Folder Storage E2E Tests
- Code of Conduct Enforcement
- Commercial Licence Page
- OpenDocs Module
- Build and Run Targets
- OpenDocs README
- Workflow Env Variables
- Vulnerability Report Contents
- Supported Versions
- Workflow Dispatch Inputs
- Web Speech Voices
- Changelog and UI Design
- Files Worker Queue
- Addon JS Runtime
- Features Documentation
- Go WASM Runtime
- About Site and Axe
- Export Format Registry
- Life Labels and Select
- People Handles
- Config Sync Tests
- Reader Voice Hosting
- Search and Replace UI
- E2E Workflow Environment
- Nginx Config Matching
- Transparency Manifest
- User-Facing Errors
- Boot Crash Handling
- Log Key Fingerprints
- Owner UI State
- Workflow Test Inputs
- User Config Cache
- Allowed Endpoint Check
- Split UI Check Script
- Zine Layout Check
- Extract Package Check
- Extract Package Skill
- Merge PR Check
- Merge PR Skill
- Measure Script
- Gojiberry Docs References
- Chromium Script
- Coverage Script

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
10. `turnOn()` - 36 edges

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

## Communities (158 total, 36 thin omitted)

### Community 0 - "End-to-End Feature Tests"
Cohesion: 0.02
Nodes (120): TestWatchMyAddress(), TestAboutTabShowsTheCreditAndTheSourceLink(), TestRightToLeftParagraphInTheEditor(), TestColumnCommands(), TestConsoleTabRunsCommandsOnTheDocuments(), TestCrashCodesAreSeparateAndScrubbed(), TestSpellingLoadsAnotherLanguagesDictionaryOnDemand(), TestRecoverySheetAndReminder() (+112 more)

### Community 1 - "UI Feature Panels"
Cohesion: 0.04
Nodes (41): Split one feature off `ui`, syncComboboxAttrs(), formsTab(), newFormsUI(), formsTab(), newFormsUI(), ghostOn(), tabButton() (+33 more)

### Community 2 - "About and Settings Panels"
Cohesion: 0.13
Nodes (26): aboutLink(), aboutPanel(), OwnerPubFingerprint(), checkStyle(), addRepositoryForm(), catalogueList(), deviceVoices(), hostOf() (+18 more)

### Community 3 - "E2E Test Suite Files"
Cohesion: 0.06
Nodes (7): TestInsertAMapFromAPlusCodeAndFromAnAddress(), recordPhrase(), TestSpeechContributionIsShownConfirmedAndWithdrawable(), TestSpeechLearnsFromACorrection(), TestSpeechRecordingsAreKeptSealedAndRemoved(), TestServiceWorkerKeepsTheAppForRepeatVisits(), TestMain()

### Community 4 - "Editor Core Modules"
Cohesion: 0.10
Nodes (6): scrubToken(), TestWithoutQueryParam(), WithoutQueryParam(), formsDeps, formsHolder, formsState

### Community 5 - "Editor Side Panels"
Cohesion: 0.08
Nodes (22): mirrorComments(), a11yObjects(), newA11yUI(), findPanel(), insertRuns(), refKinds(), refsPanel(), proposalsSig() (+14 more)

### Community 6 - "Directory Client"
Cohesion: 0.15
Nodes (11): Client, enrollmentOf(), failure(), OwnerFingerprint(), TestDirectoryClientAgainstTheDemoServer(), TestOwnerKeyEnrollmentAndSignedPublish(), TestRequireOwnerReturnsTheRowsWithErrUnenrolled(), TestRotateAndResetTheOwnerKey() (+3 more)

### Community 7 - "Encrypted Store Tests"
Cohesion: 0.16
Nodes (23): doc(), encryptedRig(), newRig(), newRigOver(), passkey(), TestCheckRecoveryKey(), TestDisableDecryptsEverythingBack(), TestDisableRefusesWhileSomethingIsConfidential() (+15 more)

### Community 8 - "Public Document Panel"
Cohesion: 0.18
Nodes (4): publicPanel(), publicStore(), setNoindex(), publicUI

### Community 9 - "Language and Stats Menus"
Cohesion: 0.06
Nodes (28): goToHeading(), documentLanguageMenu(), languageMenu(), readTime(), selectedText(), selectionLanguageMenu(), statsPanel(), statsState() (+20 more)

### Community 10 - "Owner Key Storage"
Cohesion: 0.11
Nodes (15): keepFormKey(), loadFormKey(), ExportOwnerKey(), GenerateOwnerKey(), ImportOwnerKey(), TestOwnerMarksOfOtherPeoplesRows(), TestWatchNamesAResetOfTheOwnerKey(), Host for stage 2 (+7 more)

### Community 11 - "Workflow Step Fields"
Cohesion: 0.25
Nodes (8): steps, continue-on-error, id, if, name, run, shell, uses

### Community 12 - "Encryption and Search UI"
Cohesion: 0.17
Nodes (5): signerFingerprint(), Options, UnreadableError, EraseWordMatches(), TestEraseWordIsExact()

### Community 13 - "Accessibility E2E Tests"
Cohesion: 0.08
Nodes (25): itoa(), TestAccessibilityAndTranslation(), TestCheckTabListsFindingsAndGoesToThem(), TestDocumentLanguageIsInTheReadingCopyAndTheExport(), TestExportGate(), TestFontSelectorKeyboard(), TestImageDescriptionIsInTheReadingCopy(), TestScreenReaderCopyFollowsStructure() (+17 more)

### Community 14 - "Form Fields"
Cohesion: 0.12
Nodes (7): sealNote(), sealProps(), formFieldOffset(), formKindLabel(), formProblemText(), tableOfField(), formsUI

### Community 16 - "Encryption Key E2E Tests"
Cohesion: 0.17
Nodes (27): Tests per pull request, TestTheKeyDirectoryFromALinkIsNeverAppliedUnasked(), saveConfidential(), TestAChangedKeyListIsRefusedAtUnlock(), TestAClosedPasskeyPromptIsExplainedAndRetriedWithoutAnotherPasskey(), TestEraseTheEncryptedStore(), TestHiddenNamesAreDrawnTranslatedAndStoredInEnglish(), TestLockClosesTheOpenDocumentAndAsksAboutUnsavedEdits() (+19 more)

### Community 17 - "Code Scanning Workflow"
Cohesion: 0.07
Nodes (35): name, permissions, runs-on, steps, timeout-minutes, concurrency, cancel-in-progress, group (+27 more)

### Community 18 - "Ghost Text Tests"
Cohesion: 0.07
Nodes (31): isUI(), keys(), main(), TestFeatureShots(), ghostText(), openGhost(), TestGhostTextEscapeAndEnter(), TestGhostTextInTheMiddleOfALine() (+23 more)

### Community 19 - "Link and ACL State"
Cohesion: 0.12
Nodes (7): loadBucket(), CheckDue(), TestCheckDue(), newLinks(), New(), Links, State

### Community 20 - "Editor State and Callbacks"
Cohesion: 0.06
Nodes (17): Callbacks, State, statusBar(), commentsPanel(), mentionsSection(), outlineMover(), readMentionList(), themePanel() (+9 more)

### Community 21 - "Encryption Attack Tests"
Cohesion: 0.15
Nodes (35): anchoredRig(), linkBy(), TestAConfigWithoutSealsIsRefusedWhateverItsVersion(), TestAForgedJournalCannotRekeyTheStoreToAnAttacker(), TestAJournalOnTheRealListSignedByAStrangerIsNotFinished(), TestAMissingOrCorruptConfigOverEncryptedFilesIsNotEncryptionOff(), TestAnEnableJournalOverAStoreWithOwnersIsRefused(), TestAnOldLinkIsNotReplayedAsAJournalOverALaterCopyOfTheList() (+27 more)

### Community 22 - "Owner Key Binding"
Cohesion: 0.13
Nodes (32): ownersHash(), signersOf(), bindingFor(), hasOwnerKey(), hasSigner(), journalLink(), linkMessage(), linkMessageN() (+24 more)

### Community 23 - "Security Workflow"
Cohesion: 0.06
Nodes (30): concurrency, cancel-in-progress, group, GOARCH, GOOS, name, runs-on, steps (+22 more)

### Community 24 - "Licensing and Community"
Cohesion: 0.09
Nodes (30): Contributor Covenant 2.1, Contributor Covenant Code of Conduct, GNU AGPL v3, OpenDocs commercial licence, LICENSE file, NOTICE file, Commercial licence request via issue, Before you start (+22 more)

### Community 25 - "Encrypted Store E2E"
Cohesion: 0.31
Nodes (7): TestAnInterruptedEnableIsFinishedAfterAReload(), TestAStorageQuotaFailureLeavesTheStoreAsItWas(), TestFirstSSHUnlockOnANewBrowserAsksForTheListFingerprint(), sshKeyPair(), storedText(), TestEncryptedStore(), TestEncryptedStoreWithAnSSHKey()

### Community 26 - "Print Layout and Locale"
Cohesion: 0.08
Nodes (19): setLocale(), hintColour(), hintPhrase(), evenFields(), firstFields(), imposeNote(), printPanel(), sampleLabel() (+11 more)

### Community 27 - "Owner Transaction Tests"
Cohesion: 0.12
Nodes (30): TestAnOlderValidConfigPutBackIsRefused(), TestHooksNameTheUnlockingKeyAndReportProgress(), TestRemovingTheKeyThatSignedTheIndexSignsItAgain(), NewSSHKey(), sshKeyPair(), attackerOwner(), confidentialRig(), hexOf() (+22 more)

### Community 28 - "Accessibility Check Gate"
Cohesion: 0.27
Nodes (9): exportGate(), fixLabel(), floatingObjects(), newCheckUI(), operatorGateFloor(), 7. Check tab and gated export (`checkUI`), checkDeps, checkState (+1 more)

### Community 29 - "Scripts and Commands"
Cohesion: 0.19
Nodes (7): formatToolbar(), titleOf(), builtinCommands(), runScript(), scriptsPanel(), stopScript(), scriptHost

### Community 30 - "Encryption Setup Flow"
Cohesion: 0.07
Nodes (8): UI, FirstUseError, Explain(), TestExplainAppendsTheCauseOfAFailedRollback(), TestExplainFillsTheNumbers(), TestExplainPassesOthersAndHandledThrough(), ownerList(), recipientRows()

### Community 31 - "Preferences Loading"
Cohesion: 0.23
Nodes (10): prefsSyncOn(), applyPrefs(), historySteps(), loadPrefs(), lowMemory(), rootAttrs(), setPrefs(), EncodePrefs() (+2 more)

### Community 32 - "Themes and Library"
Cohesion: 0.13
Nodes (12): newPrefsUI(), item(), newLibrary(), TestConfigIsMadeAgainWhenTheServerChanges(), TestItemNames(), TestSavedThemesComeFromTheDeviceCopy(), TestStateStartsOffAndKeepsTheDefaultSet(), TestThemeTravelsWithTheDocument() (+4 more)

### Community 33 - "Config Host Storage"
Cohesion: 0.08
Nodes (9): Host, faultyRaw, front, origFile, readOnly, recorder, sharedStorage, lapseAdapter (+1 more)

### Community 34 - "Doc Search and Speech"
Cohesion: 0.06
Nodes (59): TestAnInlineEquationStandsInItsSentence(), DeviceSecret(), openSearchDB(), recoverTo(), deltaName(), dropDeltas(), keepChange(), keepIndex() (+51 more)

### Community 35 - "Privacy Telemetry Tests"
Cohesion: 0.30
Nodes (11): TestLocalLogShowsAndExportsWhatWasSent(), TestPrivacySettingsAreInThePreferencesMenu(), TestSamplingKeepsAVisitOutAndSaysSo(), confirmServer(), newTelemetrySite(), openWithServer(), TestGlobalPrivacyControlKeepsItOff(), TestOptedOutSendsNoRequestAtAll() (+3 more)

### Community 36 - "Zine Imposition Export"
Cohesion: 0.05
Nodes (74): Add a zine layout, main(), exportImposed(), TestAMiniZineExportsAsAnImposedPDF(), TestAPerfectBoundBookExportsAsAnImposedPDF(), TestASaddleStitchBookletExportsAsAnImposedPDF(), TestPrintOptionsGrowTheImposedSheet(), TestThePreviewShowsTheImposedSides() (+66 more)

### Community 37 - "Read Aloud Player"
Cohesion: 0.20
Nodes (14): networkVoices(), newReader(), pauseReading(), pickVoice(), publishRead(), ReadBar(), readErrorWords(), showRead() (+6 more)

### Community 38 - "Piper Voice Bytes"
Cohesion: 0.17
Nodes (6): From(), Of(), openVoiceCache(), voiceURL(), cacheStore, jsFetcher

### Community 40 - "Privacy UI"
Cohesion: 0.20
Nodes (5): browserFamily(), dntOn(), newPrivacy(), tabValue(), privacyUI

### Community 41 - "Nightly Workflow"
Cohesion: 0.10
Nodes (20): name, runs-on, steps, timeout-minutes, jobs, full-tests, name, on (+12 more)

### Community 42 - "Directory Owner Enrollment"
Cohesion: 0.19
Nodes (5): Dir, dirMarks, DirError(), TestDirErrorNamesTheDirectoryFailures(), webOwnerDelete()

### Community 43 - "Read Aloud Host"
Cohesion: 0.20
Nodes (6): onOff(), runeIndexAt(), TestOnOff(), TestRuneIndexAtFindsTheRuneHoldingAUnit(), TestUTF16IndexCountsSurrogatePairs(), utf16Index()

### Community 44 - "Accessibility Switch Scanning"
Cohesion: 0.29
Nodes (6): dwellMillis(), scanMillis(), scanName(), setAccess(), usable(), accessUI

### Community 45 - "Encrypted Host Config"
Cohesion: 0.11
Nodes (12): HasEncryptedFiles(), Inspect(), ReadOnly(), bare, PublicOf(), parseOwner(), parseOwners(), encSealedHint() (+4 more)

### Community 46 - "Server Sync and Migration"
Cohesion: 0.09
Nodes (6): filesReply, CallFiles(), startFilesWorker(), configExtra, fontDraft, shareIncoming

### Community 47 - "Addons Management"
Cohesion: 0.15
Nodes (13): a(), addonInstall(), addonLabel(), addonModels(), addonRemove(), nonEmpty(), newAddonsUI(), askSpellAddon() (+5 more)

### Community 48 - "Links and Search Tests"
Cohesion: 0.22
Nodes (12): submitSteps(), submitSteps(), checkLink(), newLink(), TestShareLinks(), indexLine(), sealedIndex(), searchFor() (+4 more)

### Community 49 - "Push Notifications"
Cohesion: 0.39
Nodes (11): ensurePush(), pushFail(), pushPost(), pushRegistration(), pushResync(), pushSection(), pushServerOK(), pushSubscription() (+3 more)

### Community 50 - "Bug Report Template"
Cohesion: 0.13
Nodes (14): description, label, options, render, value, body, attributes, id (+6 more)

### Community 51 - "Preference Settings"
Cohesion: 0.11
Nodes (12): fontItem(), pickFile(), pickPrefsFile(), onOff(), prefGroups(), prefsButton(), prefSettings(), The blocker: shared helpers live in feature files (+4 more)

### Community 52 - "Pages Deploy Workflow"
Cohesion: 0.07
Nodes (28): concurrency, cancel-in-progress, group, environment, name, runs-on, steps, timeout-minutes (+20 more)

### Community 54 - "Collaboration Notices"
Cohesion: 0.15
Nodes (10): authorOrSomeone(), commentSignature(), newCollabUI(), 10. Collaboration notices (`collabUI`), Open questions for approval, TestWhatOthersChangedWhileOffline(), awayState, collabDeps (+2 more)

### Community 55 - "Map Geocoding"
Cohesion: 0.18
Nodes (12): Config(), AddressOK(), clients(), find(), hasAttr(), host(), TestAddressOK(), TestClientsAreKeptUntilTheAddressesChange() (+4 more)

### Community 56 - "Key Store Management"
Cohesion: 0.09
Nodes (8): TestAStaleTabCannotOverwriteKeyChangesMadeInAnother(), change, New(), sameConfig(), NewKey, Store, checkNew(), recoverable()

### Community 57 - "Feature Request Template"
Cohesion: 0.17
Nodes (11): description, label, body, attributes, id, type, validations, description (+3 more)

### Community 58 - "Lint Configuration"
Cohesion: 0.17
Nodes (11): exclude-functions, formatters, enable, linters, default, enable, settings, run (+3 more)

### Community 59 - "Equation Objects"
Cohesion: 0.24
Nodes (8): documentEquations(), elementsSections(), equationKey(), fieldKey(), imageKey(), objectKeys(), tableKey(), equationRef

### Community 60 - "Prefs Parsing Tests"
Cohesion: 0.39
Nodes (8): ParsePrefs(), TestDwellAndScanSettingsKeepOnlyTheirKnownSteps(), TestEncodedPrefsReadBackTheSame(), TestParsePrefsColourBlindSafeColours(), TestParsePrefsKeepsWhatIsKnownAndDropsTheRest(), TestParsePrefsLanguageThemeAndAutoClose(), TestParsePrefsRefusesWhatIsNotAPreferencesFile(), TestTextScaleFollowsTheTextSizeSetting()

### Community 62 - "PR Workflow"
Cohesion: 0.13
Nodes (14): name, runs-on, timeout-minutes, concurrency, cancel-in-progress, group, jobs, browser-smoke (+6 more)

### Community 63 - "Workflow Steps"
Cohesion: 0.29
Nodes (12): steps, BASE, GOARCH, GOOS, steps, env, id, if (+4 more)

### Community 64 - "Encryption Disable and Scope"
Cohesion: 0.25
Nodes (21): recoveryCheckDue(), WriteConfig(), forgetStoreMemory(), Capacity(), ConfigKey(), KeysUsedKey(), Label(), read() (+13 more)

### Community 65 - "Fidelity and Save Choice"
Cohesion: 0.18
Nodes (5): downloadChoices(), State, fidelityReport(), TestFidelityStateChoosesAFormatOnOfferAndReportsIt(), TestImportReportIsKeptWithTheDocument()

### Community 66 - "Contribution Guidelines"
Cohesion: 0.27
Nodes (10): Pull request checklist, make generate, make lint, make vet test, Code comment rules, Development setup, make generate, make lint (+2 more)

### Community 67 - "Refactor Plan"
Cohesion: 0.13
Nodes (14): 7.0 Decisions, Context for a new session, Findings behind this plan, For every pull request, Order and dependencies, Phase 0: Decide scope, Phase 2: Documentation, Phase 3: Split `cmd/opendocs` (+6 more)

### Community 68 - "Language and Translation Help"
Cohesion: 0.12
Nodes (15): newLangUI(), generate(), llmAddon(), pairModel(), translateAddon(), askHelp(), helpLabel(), useHelp() (+7 more)

### Community 69 - "Folder Save Target"
Cohesion: 0.20
Nodes (5): lastTarget(), newFolderUI(), folderDeps, folderState, folderUI

### Community 71 - "CSP and Read Marks"
Cohesion: 0.17
Nodes (12): TestNetworkVoicesAreChosenOnlyOnPurpose(), TestReadingAloudMarksTheSentenceAndTheWord(), TestTheReaderVoiceIsChosenByAccentAndGender(), read(), TestBaseHrefStaysOnTheOrigin(), TestNginxSendsSecurityHeadersFromEveryLocation(), TestSandboxFrameHasItsOwnPolicyAndGuard(), expectedScriptSrc() (+4 more)

### Community 72 - "Graphify Skill Docs"
Cohesion: 0.28
Nodes (9): graphify skill (.claude), graphify knowledge graph, graphify CLI lookup commands, graphify-out/graph.json, graphify query, path and explain, graphify-out/GRAPH_REPORT.md, graphify usage rules, graphify update command (+1 more)

### Community 73 - "Encryption Config Lifecycle"
Cohesion: 0.23
Nodes (7): cloneConfig(), dropLists(), frameSigner(), keeper(), newRecorder(), signerPubs(), storedUnits()

### Community 74 - "HTTP Handlers and Tests"
Cohesion: 0.12
Nodes (7): TestLockClearsTranslationsIssuesAndReplyDrafts(), cors(), TestLanguageTab(), TestOpenAShareLinkFromTheAddress(), headerLog, BearerTransport, noCredentials

### Community 75 - "Recovery Sheet"
Cohesion: 0.29
Nodes (10): printRecoverySheet(), NewRecoveryKey(), RecoveryQR(), RecoveryFingerprint(), RecoverySheet(), gridOf(), TestRecoveryQRDrawsTheCodeOfTheKeyAndNothingElse(), TestRecoverySheetHasTheQRCodeOnlyWhenAsked() (+2 more)

### Community 76 - "Locale Catalog"
Cohesion: 0.31
Nodes (8): initLocale(), fetchLangPack(), langCodes(), useLocale(), Catalog(), SetLocale(), TestSetLocaleChangesWhatLocaleReads(), TestTAndTnFollowTheLocale()

### Community 77 - "Accessibility DOM Mirror"
Cohesion: 0.44
Nodes (6): domPosition(), mirrorPosition(), mirrorRoot(), streamRunes(), streamToDOM(), labelCanvas()

### Community 78 - "Share Link UI"
Cohesion: 0.24
Nodes (8): pageDoc(), shareParams(), newShareUI(), 9. Share link and server target (`shareUI`), Addendum: the second set, How the groups were found, shareDeps, shareUI

### Community 79 - "Sandbox and Offline Tests"
Cohesion: 0.12
Nodes (15): siteWithNginxHeaders(), TestOnlineScriptFrameKeepsTheSandboxAttributeAndAnOpaqueDestination(), TestPageWorksUnderTheNginxPolicy(), TestRecoverySheetPrintsUnderTheNginxPolicy(), TestSandboxFileDoesNothingAtTopLevelOrInAForeignFrame(), TestScriptsTabWorksOfflineUnderTheServiceWorker(), TestDownloadAReaderVoiceAndReadWithIt(), TestReadWithVoicesOnAServer() (+7 more)

### Community 80 - "CI Targeted Testing"
Cohesion: 0.32
Nodes (6): Continuous integration, Build-tag sets, Test targets, full_run(), targeted-tests.sh script, vet_e2e()

### Community 81 - "Public Link Publishing"
Cohesion: 0.40
Nodes (3): fragmentOf(), publicOffer(), TestPublicLinkPublishesAndTheLinksOpen()

### Community 82 - "Directory Pin Owners"
Cohesion: 0.14
Nodes (4): Key, OwnerState, SeqNote(), TestSeqNoteOnlyWhenTheNumberChanged()

### Community 83 - "Encryption Attack E2E"
Cohesion: 0.28
Nodes (12): docsText(), editConfig(), lockWhileLanguageRequestRuns(), reloadToSave(), TestAConfigWithItsSealsStrippedIsRefusedAtUnlock(), TestADeletedOrCorruptConfigIsNotEncryptionOff(), TestAForgedJournalIsRefusedInThePage(), TestAGrammarCheckFinishingAfterLockIsDropped() (+4 more)

### Community 85 - "E2E Workflow"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, jobs, name, permissions, contents, issues

### Community 86 - "Scheduled Workflow Inputs"
Cohesion: 0.22
Nodes (9): default, description, type, experimental, on, schedule, workflow_dispatch, cron (+1 more)

### Community 87 - "Dependabot Config"
Cohesion: 0.29
Nodes (6): interval, updates, directory, package-ecosystem, schedule, version

### Community 88 - "Workflow Action Inputs"
Cohesion: 0.29
Nodes (7): with, args, check-latest, fetch-depth, go-version, persist-credentials, version

### Community 89 - "Local Queue CRDT"
Cohesion: 0.32
Nodes (3): newLocalQueue(), Not extracted, localQueue

### Community 90 - "Diagram and Addon Editing"
Cohesion: 0.07
Nodes (26): installedModel(), diagramAddon(), diagramEditControl(), diagramKindLabel(), diagramReset(), diagramSection(), drawDiagram(), editDiagram() (+18 more)

### Community 91 - "Export and Check Tests"
Cohesion: 0.17
Nodes (12): importMarkdown(), runCheck(), TestCheckTabFindsTableHeadersAndTypedLists(), TestCheckTabFixesAnEmptyHeading(), TestOperatorMinimumExportGate(), exportHTML(), TestInsertAnEquationRequireItsAlternativeAndExportIt(), TestExportedHTMLPassesAxe() (+4 more)

### Community 92 - "Workflow Step Settings"
Cohesion: 0.25
Nodes (8): with, check-latest, go-version, if-no-files-found, name, path, persist-credentials, retention-days

### Community 93 - "Graph Findings Plan"
Cohesion: 0.25
Nodes (7): Findings, Graph maintenance, Inferred edges on `T()` are correct, Knowledge graph findings and follow-up plan, Plan, `ui` bridges 34 communities, Weakly connected nodes are documentation

### Community 94 - "Issue Template Config"
Cohesion: 0.33
Nodes (5): blank_issues_enabled, contact_links, about, name, url

### Community 95 - "Directory Alerts and Pins"
Cohesion: 0.12
Nodes (5): Alert, AlertKind, Directory, PublishRequest, WatchResult

### Community 96 - "Accessibility E2E Tests"
Cohesion: 0.52
Nodes (6): openWithPrefs(), TestDwellClickActivatesAControlTheRestingPointerIsOn(), TestDwellClickIsCancelledByMovingAway(), TestDwellClickIsOffUnlessAsked(), TestSwitchScanningHandsTheKeyboardToTheDocumentAndBack(), TestSwitchScanningLightsControlsAndSpaceChoosesOne()

### Community 97 - "Error Display E2E Tests"
Cohesion: 0.52
Nodes (6): checkErrorBox(), TestALockedStoreErrorIsInWordsWithDetailsBehindADisclosure(), TestAnErrorIsTranslated(), TestAnUnknownErrorIsGenericWithDetails(), TestTheStaleTabErrorHidesTheGoText(), visible()

### Community 98 - "Repository Review Findings"
Cohesion: 0.17
Nodes (11): chosenServerStore(), Checked, nothing found, Findings recorded, not fixed in Phase 7, Findings to fix, Whole-repository review, 2026-12-20, ConfirmedServer(), NewDir(), ServerToken() (+3 more)

### Community 99 - "Lint Job"
Cohesion: 0.50
Nodes (4): lint, name, runs-on, timeout-minutes

### Community 100 - "Targeted Tests Job"
Cohesion: 0.50
Nodes (4): targeted-tests, name, runs-on, timeout-minutes

### Community 101 - "Image Repos and Tokens"
Cohesion: 0.21
Nodes (10): pageEndpoint(), firstEnabled(), images(), loadOperatorRepos(), hubURL(), keepToken(), keptToken(), liveProps() (+2 more)

### Community 103 - "Architecture Overview"
Cohesion: 0.33
Nodes (5): Architecture, Packages, Serving, Storage and encryption, Two WebAssembly programs

### Community 104 - "Command Split Docs"
Cohesion: 0.16
Nodes (11): pageBase(), newSpeechUI(), Packages, Risks, Splitting cmd/opendocs: boundary map, zoomLabel(), Form, Host (+3 more)

### Community 105 - "Outline and Media"
Cohesion: 0.23
Nodes (8): outlinePanel(), tocControls(), documentMedia(), mediaErrors(), mediaItem(), safeMediaURL(), syncMediaMarks(), mediaRef

### Community 106 - "Audio Playback"
Cohesion: 0.16
Nodes (4): startRecorder(), playback, webAudio, recorder

### Community 107 - "Security Reporting Policy"
Cohesion: 0.67
Nodes (3): Code of Conduct enforcement reporting, Private vulnerability reporting, Seven-day acknowledgement target

### Community 108 - "Browser E2E Testing"
Cohesion: 0.67
Nodes (3): Browser tests, End-to-end tests, axe-core test-only dependency

### Community 110 - "Export Formats Fidelity"
Cohesion: 0.25
Nodes (7): Fidelity, Formats, Formats and fidelity, Preview, Print options, Tests, Zine layouts

### Community 111 - "CSP Design Doc"
Cohesion: 0.15
Nodes (12): 1. The Scripts sandbox, 2. Keeping hashes in sync, 3. Hosted voices and workers, 4. Browser test, 5. Pull requests, Decisions, Design: a Content Security Policy without `'unsafe-inline'` (PLAN.md Phase 5.2), Offline and navigation (+4 more)

### Community 112 - "Folder Storage E2E Tests"
Cohesion: 0.70
Nodes (4): resetFolder(), TestAFolderWhosePermissionLapsedNeedsAClick(), TestAFolderWhosePermissionLapsesDuringTheSession(), TestSavingToAChosenFolder()

### Community 118 - "Workflow Env Variables"
Cohesion: 0.40
Nodes (5): EXPERIMENTAL, GH_TOKEN, RUN_URL, TESTS, env

### Community 121 - "Workflow Dispatch Inputs"
Cohesion: 0.40
Nodes (5): run, default, description, options, type

### Community 122 - "Web Speech Voices"
Cohesion: 0.21
Nodes (4): speechAPI(), speechSupported(), webSpeech, webSpeechEngine

### Community 123 - "Changelog and UI Design"
Cohesion: 0.12
Nodes (17): Changelog, Unreleased, newEncUI(), locationNodes(), Design: moving the directory, owner and panel code into `internal/enc`, Findings, Order of pull requests, Risks (+9 more)

### Community 125 - "Addon JS Runtime"
Cohesion: 0.21
Nodes (6): Get(), Has(), putFloat32(), TestPutFloat32IsLittleEndian(), jsRuntime, localWhisper

### Community 130 - "About Site and Axe"
Cohesion: 0.20
Nodes (8): The about page, Turning the site on, TestAboutPageHasNoAccessibilityViolationsAxe(), TestDialogFocusIsTrappedAndReturned(), TestMenuEntryChosenWithTheKeyboard(), TestMenusAreOperatedWithTheArrowKeys(), TestNoAccessibilityViolationsAxe(), TestSidePanelTabsAreOperatedWithTheArrowKeys()

### Community 131 - "Export Format Registry"
Cohesion: 0.24
Nodes (4): Exporters(), Register(), exporter, request

### Community 132 - "Life Labels and Select"
Cohesion: 0.27
Nodes (8): lifeLabel(), personLifeLabel(), personLifeOptions(), roleLabel(), TestLinkLabelsFallBack(), SelectOf(), When(), TestSelectOfSelectsTheCurrentValue()

### Community 133 - "People Handles"
Cohesion: 0.36
Nodes (8): newState(), TestHandleCharsAreReplaced(), TestHandleOfUsesTheNameBeforeTheAt(), TestHandlesOfSharedNamesGetNumberedSuffixes(), TestHasIsCaseInsensitive(), TestLinkLifetimeFollowsTheChosenKey(), TestSnapshotCountsIncomingAndInUse(), TestUnknownAddressHasNoHandle()

### Community 134 - "Config Sync Tests"
Cohesion: 0.42
Nodes (6): contains(), openOnSettingsServer(), settingsSite(), TestAFontOfMyOwnIsKeptAndUsable(), TestPreferencesFollowThePersonWhenAsked(), TestShareAThemeAsAFile()

### Community 135 - "Reader Voice Hosting"
Cohesion: 0.31
Nodes (6): readerMenu(), ensureHosted(), hostedAvailable(), ensurePiper(), loadVoiceRepos(), readerSet

### Community 137 - "E2E Workflow Environment"
Cohesion: 0.29
Nodes (7): env, name, runs-on, timeout-minutes, CHROMIUM, E2E_BROWSER_LOGS, e2e

### Community 138 - "Nginx Config Matching"
Cohesion: 0.43
Nodes (3): Config, Header, Location

### Community 139 - "Transparency Manifest"
Cohesion: 0.33
Nodes (5): Keeping it current, Known gaps, Transparency manifest, What a manifest cannot say, What it lists

### Community 143 - "Log Key Fingerprints"
Cohesion: 0.67
Nodes (3): LogKeyFingerprint(), NormalizeFingerprint(), TestLogKeyFingerprintsAreComparable()

### Community 144 - "Owner UI State"
Cohesion: 0.50
Nodes (3): ownerUI, lastUsedHere(), publicSaved

### Community 145 - "Workflow Test Inputs"
Cohesion: 0.50
Nodes (4): tests, default, description, type

## Knowledge Gaps
- **29 isolated node(s):** `github.com/elaous/opendocs`, `Code of Conduct enforcement reporting`, `Seven-day acknowledgement target`, `Browser tests`, `axe-core test-only dependency` (+24 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 495 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **36 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `T()` connect `Print Layout and Locale` to `End-to-End Feature Tests`, `UI Feature Panels`, `About and Settings Panels`, `Editor Side Panels`, `Directory Client`, `Public Document Panel`, `Language and Stats Menus`, `Form Fields`, `Local Model Aliases`, `Link and ACL State`, `Editor State and Callbacks`, `Accessibility Check Gate`, `Scripts and Commands`, `Encryption Setup Flow`, `Preferences Loading`, `Themes and Library`, `Doc Search and Speech`, `Read Aloud Player`, `Privacy UI`, `Directory Owner Enrollment`, `Encrypted Host Config`, `Addons Management`, `Push Notifications`, `Preference Settings`, `Collaboration Notices`, `Equation Objects`, `Encryption Disable and Scope`, `Fidelity and Save Choice`, `Language and Translation Help`, `Locale Catalog`, `Accessibility DOM Mirror`, `Share Link UI`, `Directory Pin Owners`, `Diagram and Addon Editing`, `Graph Findings Plan`, `Repository Review Findings`, `Command Split Docs`, `Outline and Media`, `Changelog and UI Design`, `Life Labels and Select`, `Reader Voice Hosting`, `Search and Replace UI`, `Store Change Notifications`, `Log Key Fingerprints`?**
  _High betweenness centrality (0.128) - this node is a cross-community bridge._
- **Are the 136 inferred relationships involving `T()` (e.g. with `addonLabel()` and `diagramEditControl()`) actually correct?**
  _`T()` has 136 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/elaous/opendocs`, `Code of Conduct enforcement reporting`, `Seven-day acknowledgement target` to the rest of the system?**
  _29 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `End-to-End Feature Tests` be split into smaller, more focused modules?**
  _Cohesion score 0.01941420715969027 - nodes in this community are weakly interconnected._
- **Why does `ui` connect `UI Feature Panels` to `Editor Side Panels`, `Public Document Panel`, `Language and Stats Menus`, `Form Fields`, `Link and ACL State`, `Editor State and Callbacks`, `Print Layout and Locale`, `Accessibility Check Gate`, `Scripts and Commands`, `Themes and Library`, `Doc Search and Speech`, `Zine Imposition Export`, `Script Document Format`, `Privacy UI`, `Server Sync and Migration`, `Addons Management`, `Push Notifications`, `Preference Settings`, `Collaboration Notices`, `Equation Objects`, `Fidelity and Save Choice`, `Refactor Plan`, `Language and Translation Help`, `Folder Save Target`, `Share Link UI`, `Console Session`, `Local Queue CRDT`, `Diagram and Addon Editing`, `Graph Findings Plan`, `Repository Review Findings`, `Image Repos and Tokens`, `Command Split Docs`, `Changelog and UI Design`, `Export Format Registry`, `Search and Replace UI`, `Owner UI State`?**
  _High betweenness centrality (0.079) - this node is a cross-community bridge._
- **Are the 34 inferred relationships involving `ui` (e.g. with `Unreleased` and `Split one feature off `ui``) actually correct?**
  _`ui` has 34 INFERRED edges - model-reasoned connections that need verification._
- **Should `UI Feature Panels` be split into smaller, more focused modules?**
  _Cohesion score 0.04396266184884071 - nodes in this community are weakly interconnected._