// clippy.js is task #109's own just-for-fun example plugin: a
// Clippy-style helper that offers unsolicited (but harmless -- it
// only ever logs to the Plugins panel, never edits the document on
// its own) writing tips through the same OnDesign.* API any other
// plugin uses. Load it the same way as any other plugin: paste this
// whole file into the Plugins panel (toolbar's Plugins button) and
// click Load, then click "Run: Ask Clippy for a Tip" as many times
// as you like.
(function () {
  var tips = [
    "It looks like you're writing a document. Would you like help starting a sentence with \"Furthermore\"?",
    "Have you considered that this paragraph might be a bulleted list in disguise?",
    "Pro tip: three consecutive adverbs is a personal record, not a style choice.",
    "This sentence has 47 words. Clippy read it twice and still isn't sure what it means.",
    "Studies show that no study has ever shown what this sentence claims.",
    "Have you tried turning your document off and on again?",
    "Clippy suggests: fewer em dashes. Or perhaps -- more?",
    "It looks like you're about to use \"utilize\" instead of \"use\". Bold choice.",
    "This might be a great place for a semicolon; or possibly not.",
    "Clippy has reviewed your work and has no notes. This has never happened before.",
  ];

  self.askClippy = function () {
    var tip = tips[Math.floor(Math.random() * tips.length)];
    self.OnDesign.log('📎 ' + tip);
  };

  self.OnDesign.registerCommand('askClippy', 'Ask Clippy for a Tip');
})();
