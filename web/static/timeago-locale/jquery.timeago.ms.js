(function (factory) {
  if (typeof define === 'function' && define.amd) {
    define(['jquery'], factory);
  } else if (typeof module === 'object' && typeof module.exports === 'object') {
    factory(require('jquery'));
  } else {
    factory(jQuery);
  }
}(function (jQuery) {
  // Malay
  jQuery.timeago.settings.strings = {
    prefixAgo: null,
    prefixFromNow: null,
    suffixAgo: "yang lalu",
    suffixFromNow: "dari sekarang",
    seconds: "kurang daripada seminit",
    minute: "kira-kira seminit",
    minutes: "%d minit",
    hour: "kira-kira sejam",
    hours: "kira-kira %d jam",
    day: "sehari",
    days: "%d hari",
    month: "kira-kira sebulan",
    months: "%d bulan",
    year: "kira-kira setahun",
    years: "%d tahun"
  };
}));

