// straighten-quotes.js is another of task #104's own example plugins:
// a small, realistic use of the write half of the OpenDocs.* API
// (findReplace) -- normalizes "smart"/curly quotes and en/em dashes
// (the kind Markdown-shortcut typing never produces, but pasting from
// Word or a web page often does) back to their plain ASCII
// equivalents, useful before pasting a document into something that
// mishandles Unicode punctuation. findReplace does a literal,
// whole-document substitution (see pluginapi.go's own doc comment),
// which is exactly what this needs -- no positional "is this an
// opening or closing quote" logic required going in this direction,
// unlike the reverse (straight-to-curly) transform, which is why this
// example goes this way round.
(function () {
  var replacements = [
    ['‘', "'"], // left single quote
    ['’', "'"], // right single quote
    ['“', '"'], // left double quote
    ['”', '"'], // right double quote
    ['–', '-'], // en dash
    ['—', '--'], // em dash
    ['…', '...'], // ellipsis
  ];

  self.straightenQuotes = function () {
    var chain = Promise.resolve();
    var totalCount = 0;
    replacements.forEach(function (pair) {
      chain = chain
        .then(function () { return self.OpenDocs.findReplace(pair[0], pair[1]); })
        .then(function (n) { totalCount += n; });
    });
    return chain.then(function () {
      self.OpenDocs.log('Straightened ' + totalCount + ' character' + (totalCount === 1 ? '' : 's') + '.');
    });
  };

  self.OpenDocs.registerCommand('straightenQuotes', 'Straighten Quotes & Dashes');
})();
