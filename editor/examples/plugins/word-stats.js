// word-stats.js is one of task #104's own example plugins: a small,
// realistic use of the read-only half of the OpenDocs.* API
// (getText) -- reports word/character counts and an estimated
// reading time, the same kind of number a writer actually wants
// mid-draft, computed from the document's own plain text rather than
// duplicating what the toolbar's own live word count already shows
// (this is deliberately a plugin, not a toolbar feature, precisely to
// demonstrate that a plugin *can* compute its own derived stats from
// OpenDocs.getText() alone).
(function () {
  var WORDS_PER_MINUTE = 200; // a commonly cited average adult silent-reading speed

  self.reportStats = function () {
    return self.OpenDocs.getText().then(function (text) {
      var words = text.trim().length === 0 ? [] : text.trim().split(/\s+/);
      var wordCount = words.length;
      var charCount = text.length;
      var minutes = Math.max(1, Math.round(wordCount / WORDS_PER_MINUTE));
      self.OpenDocs.log(
        wordCount + ' words, ' + charCount + ' characters, ' +
        '~' + minutes + ' minute' + (minutes === 1 ? '' : 's') + ' to read'
      );
    });
  };

  self.OpenDocs.registerCommand('reportStats', 'Word & Reading Time Stats');
})();
