/*!
 * akatsuki_src.js
 * Copyright (C) 2016 Morgan Bazalgette and Giuseppe Guerra
 * Copyright (C) 2017 Akatsuki
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program.  If not, see <http://www.gnu.org/licenses/>.
 */

// this object contains tiny snippets that were deemed too small to be worth
// their own file.

const PREMIUM_PRICE_PER_MONTH = 5.0;

var singlePageSnippets = {
  "/clans": function () {
    page = 0 === page ? 1 : page;

    function buildClanPPItem(v, idx) {
      return $("<tr class='l-clan' />").append(
        $("<td />").text("#" + (50 * (page - 1) + idx)),
        $("<td />").html(
          "<a href='/c/" +
            v.id +
            "?mode=" +
            favouriteMode +
            "&rx=" +
            rx +
            "' title='" +
            escapeHTML(T("View clan")) +
            "'>" +
            // TODO: uncomment it once we have the tag in the API response
            // escapeHTML(`[${v.tag}] ${v.name}`) +
            escapeHTML(v.name) +
            "</a>"
        ),
        $("<td class='center aligned' />").html(
          scoreOrPP(v.chosen_mode.ranked_score, v.chosen_mode.pp)
        ),
        $("<td class='center aligned' />").text(
          v.chosen_mode.accuracy.toFixed(2) + "%"
        ),
        $("<td class='center aligned' />").html(
          addCommas(v.chosen_mode.playcount)
        )
      );
    }

    function buildClan1sItem(v, idx) {
      return $("<tr class='l-clan' />").append(
        $("<td />").text("#" + (50 * (page - 1) + idx)),
        $("<td />").html(
          "<a href='/c/" +
            v.clan +
            "?mode=" +
            favouriteMode +
            "&rx=" +
            rx +
            "' title='" +
            escapeHTML(T("View clan")) +
            "'>" +
            escapeHTML(`[${v.tag}] ${v.name}`) +
            "</a>"
        ),
        $("<td class='center aligned' />").html(addCommas(v.count))
      );
    }

    function loadClanLeaderboard() {
      var wl = window.location;
      window.history.replaceState(
        "",
        document.title,
        wl.pathname +
          "?mode=" +
          favouriteMode +
          "&p=" +
          page +
          "&rx=" +
          rx +
          "&sort=" +
          sort +
          wl.hash
      );

      apiRoute = sort == "1s" ? "first" : "all";

      api(
        `clans/stats/${apiRoute}`,
        {
          m: favouriteMode,
          p: page,
          l: 50,
          rx: rx,
        },
        function (data) {
          var tb = $(".ui.table tbody");
          tb.find("tr").remove();
          if (data.clans == null) {
            disableSimplepagButtons(true);
            data.clans = [];
          }

          var i = 0;
          data.clans.forEach(function (v) {
            i++; // cursed
            if (sort == "1s") {
              clanItem = buildClan1sItem(v, i);
            } else {
              clanItem = buildClanPPItem(v, i);
            }

            tb.append(clanItem);
          });
          disableSimplepagButtons(data.clans.length < 50);
        }
      );
    }

    function scoreOrPP(s, pp) {
      if (pp === 0) {
        return "<b>" + addCommas(s) + "</b>";
      }

      return "<b>" + addCommas(pp) + "pp</b> (" + addCommas(s) + ")";
    }

    $("#rx-menu ." + rx + ".item").addClass("active");
    $("#sort-menu ." + ("1s" === sort ? 0 : 1) + ".item").addClass("active");
    toggleModeAvailability(favouriteMode, rx);

    loadClanLeaderboard();
    setupSimplepag(loadClanLeaderboard);

    $("#mode-menu .item").on("click", function (e) {
      e.preventDefault();
      $("#mode-menu .active.item").removeClass("active");
      $(this).addClass("active");
      favouriteMode = $(this).data("mode");
      page = 1;
      toggleModeAvailability(favouriteMode, rx);
      loadClanLeaderboard();
    });

    $("#rx-menu .item").on("click", function (e) {
      e.preventDefault();
      $("#rx-menu .active.item").removeClass("active");
      $(this).addClass("active");
      rx = $(this).data("rx");
      page = 1;
      toggleModeAvailability(favouriteMode, rx);
      loadClanLeaderboard();
    });
  },

  "/leaderboard": function () {
    page = page === 0 ? 1 : page;

    function loadLeaderboard() {
      var wl = window.location;
      window.history.replaceState(
        "",
        document.title,
        wl.pathname +
          "?mode=" +
          favouriteMode +
          "&rx=" +
          rx +
          "&p=" +
          page +
          "&sort=" +
          sort +
          (country != "" ? "&country=" + encodeURI(country) : "") +
          wl.hash
      );
      api(
        "leaderboard",
        {
          mode: favouriteMode,
          rx: rx,
          p: page,
          l: 50,
          country: country,
          sort: sort,
        },
        function (data) {
          var tb = $(".ui.table tbody");
          tb.find("tr").remove();
          if (data.users == null) {
            disableSimplepagButtons(true);
            data.users = [];
          }
          var i = 0;
          data.users.forEach(function (v) {
            codepoints = countryToCodepoints(v.country);
            tb.append(
              $("<tr class='l-player' />").append(
                $("<td />").text("#" + ((page - 1) * 50 + ++i)),
                $("<td />").html(
                  "<div class='flag-container'><a href='/leaderboard?mode=" +
                    favouriteMode +
                    "&rx=" +
                    rx +
                    "&country=" +
                    v.country.toLowerCase() +
                    "'><img src='/static/images/flags/" +
                    codepoints +
                    ".svg' class='new-flag nopad' alt='" +
                    escapeHTML(countryName(v.country)) +
                    "'></a><a href='/u/" +
                    v.id +
                    "?mode=" +
                    favouriteMode +
                    "&rx=" +
                    rx +
                    "'>" +
                    escapeHTML(v.username) +
                    "</a></div>"
                ),
                $("<td class='center aligned' />").html(
                  scoreOrPP(
                    v.chosen_mode.ranked_score,
                    v.chosen_mode.pp,
                    sort === "score"
                  )
                ),
                $("<td class='center aligned' />").text(
                  v.chosen_mode.accuracy.toFixed(2) + "%"
                ),
                $("<td class='center aligned' />").html(
                  addCommas(v.chosen_mode.playcount) +
                    " <i>(" +
                    T("lv. {{ level }}", { level: v.chosen_mode.level.toFixed(0) }) +
                    ")</i>"
                )
              )
            );
          });
          disableSimplepagButtons(data.users.length < 50);
        }
      );
    }

    function scoreOrPP(s, pp, forceScore) {
      if (pp === 0) {
        return "<b>" + addCommas(s) + "</b>";
      }

      if (forceScore) {
        return "<b>" + addCommas(s) + "</b> (" + addCommas(pp) + "pp)";
      }

      return "<b>" + addCommas(pp) + "pp</b> (" + addCommas(s) + ")";
    }

    if (country) {
      $(`[data-country=${country}]`).addClass("active");
    }

    // country stuff
    $("#country-chooser-modal").on("click", function () {
      showModal($(".ui.modal"));
    });

    $(".lb-country").on("click", function () {
      country = $(this).data("country");
      $("#country-menu .active.item").removeClass("active");
      $(this).addClass("active");
      page = 1;
      $(".ui.modal").modal("hide");
      loadLeaderboard();
    });

    toggleModeAvailability(favouriteMode, rx);
    loadLeaderboard();
    setupSimplepag(loadLeaderboard);

    $("#mode-menu .item").on("click", function (e) {
      e.preventDefault();
      $("#mode-menu .active.item").removeClass("active");
      $("#country-menu .active.item").removeClass("active");
      $(this).addClass("active");
      favouriteMode = $(this).data("mode");
      country = "";
      page = 1;
      toggleModeAvailability(favouriteMode, rx);
      loadLeaderboard();
    });

    $("#rx-menu .item").on("click", function (e) {
      e.preventDefault();
      $("#rx-menu .active.item").removeClass("active");
      $("#country-menu .active.item").removeClass("active");
      $(this).addClass("active");
      country = "";
      page = 1;
      rx = $(this).data("rx");
      toggleModeAvailability(favouriteMode, rx);
      loadLeaderboard();
    });
  },

  "/friends": function () {
    $(".ui.compact.labeled.button").on("click", function () {
      var t = $(this);
      var delAdd = t.data("deleted") == 1 ? "add" : "del";
      t.addClass("disabled");
      api(
        "friends/" + delAdd,
        { user: parseInt(t.data("userid")) },
        function (data) {
          t.removeClass("disabled");
          t.data("deleted", data.friend ? "0" : "1");
          t.removeClass("green red blue");
          t.addClass(data.friend ? (data.mutual ? "red" : "green") : "blue");
          t.find(".icon")
            .removeClass("minus plus heart")
            .removeClass("green red blue")
            .addClass(
              data.friend
                ? data.mutual
                  ? "red heart"
                  : "green minus"
                : "blue plus"
            );
          t.find("span").text(data.friend ? T("Unfriend") : T("Befriend"));
        },
        true
      );
    });
  },

  "/followers": function () {
    $(".ui.compact.labeled.button").on("click", function () {
      var t = $(this);
      var delAdd = t.data("deleted") == 1 ? "add" : "del";
      t.addClass("disabled");
      api(
        "friends/" + delAdd,
        { user: parseInt(t.data("userid")) },
        function (data) {
          t.removeClass("disabled");
          t.data("deleted", data.friend ? "0" : "1");
          t.removeClass("green red");
          t.addClass(data.friend && data.mutual ? "red" : "green");
          t.find(".icon")
            .removeClass("plus heart")
            .removeClass("green red")
            .addClass(
              data.friend && data.mutual
                  ? "red heart"
                  : "green plus"
            );
          t.find("span").text(data.friend && data.mutual ? T("Unmutual") : T("Mutual"));
        },
        true
      );
    });
  },

  "/team": function () {
    $("#everyone").on("click", function () {
      showModal($(".ui.modal"));
    });
  },

  "/register/verify": function () {
    var qu = query("u");
    setInterval(function () {
      $.getJSON(
        hanayoConf.banchoAPI + "/api/v1/verifiedStatus?u=" + qu,
        function (data) {
          if (data.result >= 0) {
            window.location.href = "/register/welcome?u=" + qu;
          }
        }
      );
    }, 5000);
  },

  "/settings": function () {
    $("#lbSizeInput").on("input", function () {
      if (isNaN(this.valueAsNumber)) this.value = "";
      else if (this.valueAsNumber > 1000) this.value = "1000";
      else if (this.valueAsNumber < 1) this.value = "1";
    }).each(function () {
      if (isNaN(this.valueAsNumber)) this.value = hanayoConf.defaultLeaderboardSize;
    });
    $("input[name='custom_badge.icon']").on("input", function () {
      $("#badge-icon").attr(
        "class",
        "circular big icon " + escapeHTML($(this).val())
      );
    });
    $("input[name='custom_badge.name']").on("input", function () {
      $("#badge-name").html(escapeHTML($(this).val()));
    });
    $("input[name='custom_badge.show']").change(function () {
      if ($(this).is(":checked")) $("#custom-badge-fields").slideDown();
      else $("#custom-badge-fields").slideUp();
    });
    var isDark = $("#dark-site").is(":checked");
    $("form").submit(function (e) {
      e.preventDefault();

      var darkSetting = $("#dark-site").is(":checked");
      if (darkSetting != isDark) {
        var cflags = document.cookie.replace(
          /(?:(?:^|.*;\s*)cflags\s*\=\s*([^;]*).*$)|^.*$/,
          "$1"
        );
        cflags = darkSetting ? +cflags | 1 : +cflags & ~1;
        document.cookie = "cflags=" + cflags + ";path=/;max-age=31536000";
      }

      var obj = formToObject($(this));
      var ps = 0;
      $(this)
        .find("input[data-sv]")
        .each(function (_, el) {
          el = $(el);
          if (el.is(":checked")) {
            ps |= el.data("sv");
          }
        });
      obj.leaderboard_size = obj.leaderboard_size !== "" ? parseInt(obj.leaderboard_size) : hanayoConf.defaultLeaderboardSize
      obj.play_style = ps;
      var f = $(this);
      api(
        "users/self/settings",
        obj,
        function (data) {
          if (darkSetting != isDark) {
            window.location.reload();
            return;
          }
          showMessage("success", T("Your new settings have been saved."));
          f.removeClass("loading");
        },
        true
      );
      return false;
    });
  },

  "/settings/userpage": function () {
    var lastTimeout = null;
    $("textarea[name='data']").on("input", function () {
      if (lastTimeout !== null) {
        clearTimeout(lastTimeout);
      }
      var v = $(this).val();
      lastTimeout = setTimeout(function () {
        $("#userpage-content").addClass("loading");
        $.post(
          "/settings/userpage/parse",
          $("textarea[name='data']").val(),
          function (data) {
            $("#userpage-content").removeClass("loading").html(data);
          },
          "text"
        );
      }, 800);
    });
    $("form").submit(function (e) {
      e.preventDefault();
      var obj = formToObject($(this));
      var f = $(this);
      api(
        "users/self/userpage",
        obj,
        function (data) {
          showMessage("success", T("Your userpage has been saved."));
          f.removeClass("loading");
        },
        function (data) {
          showMessage("error", data.message);
          f.removeClass("loading");
        },
        true
      );
      return false;
    });
  },

  "/settings/connections": function () {
    $("#unlink-discord").click(function (e) {
      e.preventDefault();
      api(
        "users/self/connections/unlink-discord",
        {},
        function () {
          showMessage("success", T("Your discord account has been unlinked."));
          setTimeout(() => { window.location.reload(); }, 1000);
        },
        true
      );
    });
    $("#unlink-twitch").click(function (e) {
      e.preventDefault();
      api(
        "users/self/connections/unlink-twitch",
        {},
        function () {
          showMessage("success", T("Your Twitch account has been unlinked."));
          setTimeout(() => { window.location.reload(); }, 1000);
        },
        true
      );
    });
    $("#unlink-osu").click(function (e) {
      e.preventDefault();
      api(
        "users/self/connections/unlink-osu",
        {},
        function () {
          showMessage("success", T("Your official osu! account has been unlinked."));
          setTimeout(() => { window.location.reload(); }, 1000);
        },
        true
      );
    });
  },

  "/settings/clansettings": function () {
    function memberName(button) {
      return $(button).closest(".content").find("a.header").text().trim();
    }
    function reload() {
      window.location.reload();
    }

    $("button[name='transfer-ownership']").click(function (e) {
      e.preventDefault();
      var question = T("Do you want to make {{- name }} the owner of your clan? Only they can undo this.", { name: memberName(this) });
      if (!confirm(question)) return;
      api("clans/transfer-ownership", { new_owner_user_id: parseInt($(this).val()) }, reload, true);
    });
    $("button[name='kick-member']").click(function (e) {
      e.preventDefault();
      if (!confirm(T("Do you want to kick {{- name }} from your clan?", { name: memberName(this) }))) return;
      api("clans/kick", { user: parseInt($(this).val()) }, reload, true);
    });

    $("#ginvite").click(function (e) {
      e.preventDefault();
      api(
        "clans/invite",
        {},
        function (data) {
          if (!data.invite) {
            return;
          }
          console.log(data);
          $("#invin").attr("value", data.invite);
          $("#invin").attr("style", "background-color: rgba(0,128,0,.5)");
          setTimeout(() => $("#invin").attr("style", null), 1100);
        },
        true
      );
    });

    $("form#register-form").submit(function (e) {
      e.preventDefault();
      var obj = formToObject($(this));
      var f = $(this);
      return api(
        "clans/settings",
        obj,
        function (data) {
          if (data.message === "tag already exists") {
            showMessage("error", T("A clan with that tag already exists!"));
            f.removeClass("loading");
            return;
          }

          showMessage("success", T("Clan Settings have been saved."));
          f.removeClass("loading");
        },
        true
      );
    });
  },

  "/premium": function () {
    var sl = $("#months-slider")[0];
    if (!sl) return; // Only shown to people who are signed in
    noUiSlider.create(sl, {
      start: [1],
      step: 1,
      connect: [true, false],
      range: {
        min: [1],
        max: [36],
      },
    });
    var us = sl.noUiSlider;
    us.on("update", function () {
      var months = us.get();
      var priceUSD = months * PREMIUM_PRICE_PER_MONTH;
      var cost = { months: (+months).toFixed(0), amount: priceUSD.toFixed(2) };
      $("#cost").html(
        months == 1
          ? T("The cost of <b>{{ months }}</b> month of Akatsuki<sup>+</sup> is <b>${{ amount }} USD</b>", cost)
          : T("The cost of <b>{{ months }}</b> months of Akatsuki<sup>+</sup> is <b>${{ amount }} USD</b>", cost)
      );
      $("input[name='os0']").attr(
        "value",
        (+months).toFixed(0) + " month" + (months == 1 ? "" : "s")
      );
      $("#paypal-amt").val(priceUSD.toFixed(2));
    });
  },

  "/settings/avatar": function () {
    $("#file").change(function (e) {
      var f = e.target.files;
      if (f.length < 1) {
        return;
      }
      var u = window.URL.createObjectURL(f[0]);
      var i = $("#avatar-img")[0];
      i.src = u;
      i.onload = function () {
        window.URL.revokeObjectURL(this.src);
      };
    });
  },

  "/settings/profbackground": function () {
    $("#colorpicker").minicolors({
      inline: true,
    });
    $("#background-type").change(function () {
      $("[data-type]:not([hidden])").attr("hidden", "hidden");
      $("[data-type=" + $(this).val() + "]").removeAttr("hidden");
    });
    function previewBackground(e, target) {
      var f = e.target.files;
      if (f.length < 1) {
        return;
      }
      var u = window.URL.createObjectURL(f[0]);
      var i = document.createElement("img");
      i.src = u;
      i.onload = function () {
        window.URL.revokeObjectURL(this.src);
      };
      $(target).empty().append(i);
    }
    $("#file").change(function (e) {
      previewBackground(e, "#image-background");
    });
    $("#giffile").change(function (e) {
      previewBackground(e, "#gif-background");
    });
  },

  "/dev/tokens": function () {
    $("#privileges-number").on("input", function () {
      $("#privileges-text").text(privilegesToString($(this).val()));
    });
  },
};

// Not $(document).ready: that can run before the scripts after this one, which some pages need.
document.addEventListener("DOMContentLoaded", function () {
  // semantic stuff
  $(".ui.checkbox").checkbox();
  setUpMenus($("#navbar .ui.dropdown, #diff-menu"));
  $(".ui.progress").progress();
  $(".ui.form").submit(function (e) {
    var t = $(this);
    if (t.hasClass("loading") || t.hasClass("disabled")) {
      e.preventDefault();
      return false;
    }
    t.addClass("loading");
    var f = t.attr("id");
    $("[form='" + f + "']").addClass("loading");
  });

  // ripple stuff
  var f = singlePageSnippets[window.location.pathname];
  if (typeof f === "function") f();
  if (typeof deferredToPageLoad === "function") deferredToPageLoad();

  // setup user search
  $("[id=user-search]").search({
    onSelect: function (val) {
      window.location.href = val.url;
      return false;
    },
    apiSettings: {
      url: "/api/v1/users/lookup?name={query}",
      onResponse: function (resp) {
        var r = {
          results: [],
        };
        $.each(resp.users, function (index, item) {
          r.results.push({
            title: escapeHTML(item.username),
            url: "/u/" + item.id,
            image: hanayoConf.avatars + "/" + item.id,
          });
        });
        return r;
      },
    },
  });
  $("[id=user-search-input]").keypress(function (e) {
    if (e.which == 13) {
      window.location.pathname = "/u/" + $(this).val();
    }
  });

  $(document).keydown(function (e) {
    var activeElement = $(document.activeElement);
    var isInput = activeElement.is(":input:not(button),[contenteditable]");
    if ((e.which === 83 || e.which === 115) && !isInput) {
      $("[id=user-search-input]").focus();
      e.preventDefault();
    }
    if (e.which === 27 && isInput) {
      activeElement.blur();
    }
  });

  // setup timeago
  $.timeago.settings.allowFuture = true;
  $("time.timeago").timeago();

  setUpLanguageList($("#language-selector select"));

  // Mobile navbar dropdowns
  $("[data-menu]").on("click", function () {
    var dropdownType = $(this).data("menu");
    var isOpen = $(this).attr("aria-expanded") == "true";
    var $dropdown = $('[data-dropdown-menu="' + dropdownType + '"]');
    var $dropdownIcon = $('[data-dropdown-icon="' + dropdownType + '"]');

    if (!isOpen) {
      $(this).attr("aria-expanded", "true");
      $dropdown.slideDown(300, function () {
        $dropdown.css("display", "");
        $dropdownIcon.removeClass("fa-caret-down").addClass("fa-caret-up");
      });
    } else {
      $(this).attr("aria-expanded", "false");
      $dropdown.slideUp(300, function () {
        $dropdown.css("display", "none");
        $dropdownIcon.removeClass("fa-caret-up").addClass("fa-caret-down");
      });
    }
  });

  // hook submit button to handle validation of username input
  // on donation pages. This code functions both for the /support
  // as well as the /premium page.
  $("#paypal-form").on("submit", function (e) {
    const le = $(this);
    e.preventDefault();
    api(
      "users/whatid",
      { name: $("#username-input").val() },
      function (data) {
        $("form>input[name='custom']").attr("value", `userid=${data.id}`);
        le.off("submit").trigger("submit");
      },
      function (data) {
        showMessage(
          "error",
          T("The username you input does not seem to exist in our systems. Please check their username and ensure that it is correct.")
        );
      },
      false
    );
  });
});

function messageCloseButton() {
  return `<button type="button" class="plain message-close" aria-label="${escapeHTML(T("Close"))}"><i class="fa-solid fa-xmark"></i></button>`;
}

// Each menu is a button and a .menu of links. Semantic's own dropdown closes as soon as the focus moves
// from its title to a link in it, so the links can't be reached with the keyboard.
function setUpMenus($menus) {
  function open($menu) {
    $menus.not($menu).each(function () { close($(this)); });
    $menu.addClass("active visible").children("button").attr("aria-expanded", "true");
  }

  function close($menu) {
    $menu.removeClass("active visible").children("button").attr("aria-expanded", "false");
  }

  $menus.on("click", function (e) {
    if ($(e.target).closest(".menu", this).length) return;
    if ($(this).hasClass("active")) close($(this));
    else open($(this));
  });
  $menus.on("keydown", function (e) {
    if (e.key !== "Escape" || !$(this).hasClass("active")) return;
    close($(this));
    $(this).children("button").trigger("focus");
  });
  $menus.on("focusout", function (e) {
    if (e.relatedTarget && !this.contains(e.relatedTarget)) close($(this));
  });
  $(document).on("click", function (e) {
    $menus.not($(e.target).closest($menus)).each(function () { close($(this)); });
  });
}

// Typing in the closed list changes it with every letter and arrow key, so "sv" for Svenska would stop at
// Suomi. After such a key, the page waits for Enter, or until the focus moves on.
function setUpLanguageList($list) {
  var typing = false;

  function show() {
    var $chosen = $list.find(":selected");
    $list.siblings("span").text($chosen.text());
    $list.siblings("img").attr("src", "/static/images/flags/" + $chosen.data("flag") + ".svg");
  }
  function use() {
    if ($list.val() == hanayoConf.language) return;
    document.cookie = "language=" + $list.val() + ";path=/;max-age=31536000";
    window.location.reload();
  }

  $list.on("pointerdown", () => { typing = false; });
  $list.on("keydown", function (e) {
    typing = e.key != "Enter";
    if (e.key == "Enter") use();
    if (e.key == "Escape") {
      $list.val(hanayoConf.language);
      show();
    }
  });
  $list.on("change", function () {
    show();
    if (!typing) use();
  });
  $list.on("blur", use);
}

$(document).on("click", ".message-close", function () {
  $(this)
    .closest(".message")
    .fadeOut(300, function () {
      $(this).remove();
    });
});

function showMessage(type, message) {
  var newEl = $(
    '<div class="ui ' +
      type +
      ' message hidden">' +
      messageCloseButton() +
      message +
      "</div>"
  );
  $("#messages-container").append(newEl);
  newEl.slideDown(300);
}

function showIdMessage(type, message, id) {
  var newEl = $(
    '<div id="' +
      id +
      '" class="ui ' +
      type +
      ' message hidden">' +
      messageCloseButton() +
      message +
      "</div>"
  );
  $("#messages-container").append(newEl);
  newEl.slideDown(300);
}

// function for all api calls
function api(endpoint, data, success, failure, post) {
  if (typeof data == "function") {
    success = data;
    data = null;
  }
  if (typeof failure == "boolean") {
    post = failure;
    failure = undefined;
  }

  if (endpoint == "leaderboard") {
    $("#main").addClass("loading");
  } else if (endpoint == "users/achievements") {
    $("#achievements").addClass("loading");
  }

  var errorMessage =
    T("An error occurred while contacting the Akatsuki API. Please report this to an Akatsuki developer.");

  $.ajax({
    method: post ? "POST" : "GET",
    dataType: "json",
    url: hanayoConf.baseAPI + "/" + endpoint,
    data: post ? JSON.stringify(data) : data,
    contentType: post ? "application/json; charset=utf-8" : "",
    success: function (data) {
      if (data.code !== undefined && data.code >= 500) {
        console.warn(data);
        showMessage("error", errorMessage);
      }

      if (endpoint == "leaderboard") {
        $("#main").removeClass("loading");
      } else if (endpoint == "users/achievements") {
        $("#achievements").removeClass("loading");
      }

      success(data);
    },
    error: function (jqXHR, textStatus, errorThrown) {
      if (
        jqXHR.status >= 400 &&
        jqXHR.status < 500 &&
        typeof failure == "function"
      ) {
        failure(jqXHR.responseJSON);
        return;
      }
      console.warn(jqXHR, textStatus, errorThrown);
      showMessage("error", errorMessage);
    },
  });
}

var modes = {
  0: "osu!",
  1: "osu!taiko",
  2: "osu!catch",
  3: "osu!mania",
};

var modesShort = {
  0: "std",
  1: "taiko",
  2: "ctb",
  3: "mania",
};

var entityMap = {
  "&": "&amp;",
  "<": "&lt;",
  ">": "&gt;",
  '"': "&quot;",
  "'": "&#39;",
  "/": "&#x2F;",
};

function escapeHTML(str) {
  return String(str).replace(/[&<>"'\/]/g, function (s) {
    return entityMap[s];
  });
}

function setupSimplepag(callback) {
  $(".simplepag .left.floated .item").on("click", function () {
    page--;
    callback();
  });
  $(".simplepag .right.floated .item").on("click", function () {
    page++;
    callback();
  });
}

function disableSimplepagButtons(right) {
  $(".simplepag .left.floated .item").prop("disabled", page <= 1);
  $(".simplepag .right.floated .item").prop("disabled", right);
}

window.URL = window.URL || window.webkitURL;

// thank mr stackoverflow
function addCommas(nStr) {
  nStr += "";
  x = nStr.split(".");
  x1 = x[0];
  x2 = x.length > 1 ? "." + x[1] : "";
  var rgx = /(\d+)(\d{3})/;
  while (rgx.test(x1)) {
    x1 = x1.replace(rgx, "$1" + "," + "$2");
  }
  return x1 + x2;
}

// allMods are in the order of their bits. The types are osu!'s own, and .mod-harder and so on have their
// colours. The numbers are what mods multiply the score by in osu!, taiko, catch and mania. Those without
// numbers make it 0 or depend on the beatmap.
var allMods = [
  ["NF", "No Fail", "easier", [0.5, 0.5, 0.5, 0.5]],
  ["EZ", "Easy", "easier", [0.5, 0.5, 0.5, 0.5]],
  ["TD", "Touch Device", "system", [1, 1, 1, 1]],
  ["HD", "Hidden", "harder", [1.06, 1.06, 1.06, 1]],
  ["HR", "Hard Rock", "harder", [1.06, 1.06, 1.12, 1]],
  ["SD", "Sudden Death", "harder", [1, 1, 1, 1]],
  ["DT", "Double Time", "harder", [1.12, 1.12, 1.06, 1]],
  ["RX", "Relax", "automation"],
  ["HT", "Half Time", "easier", [0.3, 0.3, 0.3, 0.5]],
  ["NC", "Nightcore", "harder", [1.12, 1.12, 1.06, 1]],
  ["FL", "Flashlight", "harder", [1.12, 1.12, 1.12, 1]],
  ["AT", "Auto", "automation"],
  ["SO", "Spun Out", "automation", [0.9, 0.9, 0.9, 0.9]],
  ["AP", "Autopilot", "automation"],
  ["PF", "Perfect", "harder", [1, 1, 1, 1]],
  ["4K", "4 Keys", "conversion"],
  ["5K", "5 Keys", "conversion"],
  ["6K", "6 Keys", "conversion"],
  ["7K", "7 Keys", "conversion"],
  ["8K", "8 Keys", "conversion"],
  ["FI", "Fade In", "harder", [1, 1, 1, 1]],
  ["RD", "Random", "conversion"],
  ["CN", "Cinema", "automation"],
  ["TP", "Target Practice", "conversion"],
  ["9K", "9 Keys", "conversion"],
  ["CP", "Co-op", "conversion"],
  ["1K", "1 Key", "conversion"],
  ["3K", "3 Keys", "conversion"],
  ["2K", "2 Keys", "conversion"],
  ["V2", "ScoreV2", "system", [1, 1, 1, 1]],
  ["MR", "Mirror", "conversion", [1, 1, 1, 1]],
];

// osu! shows mods in this order of their types, and alphabetically within a type.
var modTypes = ["easier", "harder", "conversion", "automation", "system"];

// getMods returns the mods that the bits of a number stand for.
function getMods(mods) {
  // Nightcore scores also have DT, and perfect ones SD.
  if (mods & 512) mods &= ~64;
  if (mods & 16384) mods &= ~32;
  return allMods
    .filter((_, i) => mods & (1 << i))
    .sort(
      ([a, , typeA], [b, , typeB]) =>
        modTypes.indexOf(typeA) - modTypes.indexOf(typeB) || a.localeCompare(b, "en")
    );
}

// scoreMultiplier returns what mods multiply a score by, such as "1.12x", or "" if there is no such number.
function scoreMultiplier(mods, mode) {
  var total = 1;
  for (var [, , , multipliers] of mods) {
    if (!multipliers) return "";
    total *= multipliers[mode];
  }
  return +total.toFixed(2) + "x";
}

// modBadges returns the HTML of a score's mods, which is empty if it has none.
function modBadges(number, mode) {
  var mods = getMods(number);
  if (mods.length === 0) return "";
  var total = scoreMultiplier(mods, mode);
  var badges = mods.map((mod) => {
    var multiplier = total && scoreMultiplier([mod], mode);
    if (total && mods.length > 1)
      multiplier = T("{{- multiplier }}, all mods together {{- total }}", { multiplier, total });
    return `<span class="mod mod-${mod[2]}" role="img" aria-label="${mod[1]}" data-name="${mod[1]}" data-multiplier="${escapeHTML(multiplier)}">${mod[0]}</span>`;
  });
  return `<span class="mods">${badges.join("")}</span>`;
}

// Pages add badges at any time, so they get their popup when somebody points at them.
$(document).on("mouseenter", ".mod", function () {
  $(this)
    .popup({
      title: $(this).data("name"),
      content: $(this).data("multiplier"),
      position: "top center",
      on: "manual",
    })
    .popup("show");
});
$(document).on("mouseleave", ".mod", function () {
  $(this).popup("hide");
});

// time format (seconds -> hh:mm:ss notation)
function timeFormat(t) {
  var h = Math.floor(t / 3600);
  t %= 3600;
  var m = Math.floor(t / 60);
  var s = t % 60;
  var c = "";
  if (h > 0) {
    c += h + ":";
    if (m < 10) {
      c += "0";
    }
    c += m + ":";
  } else {
    c += m + ":";
  }
  if (s < 10) {
    c += "0";
  }
  c += s;
  return c;
}

// http://stackoverflow.com/a/901144/5328069
function query(name, url) {
  if (!url) {
    url = window.location.href;
  }
  name = name.replace(/[\[\]]/g, "\\$&");
  var regex = new RegExp("[?&]" + name + "(=([^&#]*)|&|#|$)"),
    results = regex.exec(url);
  if (!results) return null;
  if (!results[2]) return "";
  return decodeURIComponent(results[2].replace(/\+/g, " "));
}

// Useful for forms contacting the Ripple API
function formToObject(form) {
  var inputs = form.find("input, textarea, select");
  var obj = {};
  inputs.each(function (_, el) {
    el = $(el);
    if (el.attr("name") === undefined) {
      return;
    }
    var parts = el.attr("name").split(".");
    var value;
    switch (el.attr("type")) {
      case "checkbox":
        value = el.is(":checked");
        break;
      default:
        switch (el.data("cast")) {
          case "int":
            value = +el.val();
            break;
          default:
            value = el.val();
            break;
        }
        break;
    }
    obj = modifyObjectDynamically(obj, parts, value);
  });
  return obj;
}

// > modifyObjectDynamically({}, ["nice", "meme", "dude"], "lol")
// { nice: { meme: { dude: 'lol' } } }
function modifyObjectDynamically(obj, inds, set) {
  if (inds.length === 1) {
    obj[inds[0]] = set;
  } else if (inds.length > 1) {
    if (typeof obj[inds[0]] !== "object") obj[inds[0]] = {};
    obj[inds[0]] = modifyObjectDynamically(obj[inds[0]], inds.slice(1), set);
  }
  return obj;
}

// T translates a text into the page's language, and fills in the values: {{ name }} is escaped, as texts
// can have HTML, and {{- name }} isn't. scripts/translations finds the texts by these calls, so write
// them out there.
function T(text, values) {
  var translated = (hanayoConf.translations || {})[text] || text;
  return translated.replace(/{{(-?) (\w+) }}/g, function (_, raw, name) {
    return raw ? values[name] : escapeHTML(values[name]);
  });
}

// showModal opens a popup. While it's open, the page behind it can't be used, and the keyboard goes back to
// where it was when it closes.
function showModal($modal) {
  var before = document.activeElement;
  var $page = $("#app, .footer, .skip-link");
  $modal
    .attr({ role: "dialog", "aria-modal": "true", tabindex: -1 })
    .modal({
      autofocus: false,
      onShow: () => $page.prop("inert", true),
      onHide: () => $page.prop("inert", false),
      onHidden: () => before && before.focus(),
    })
    // Not onVisible: Semantic takes the focus away right after that.
    .modal("show", () => $modal.trigger("focus"));
}

$(document).on("click", ".modal-close", function () {
  $(this).closest(".ui.modal").modal("hide");
});

// Menus mark the chosen item, and those that are off, with a class. Screen readers need attributes.
var menus = "#mode-menu, #rx-menu, #cmode-menu, #sort-menu, #country-menu, #chart-menu";
function describeMenuItems() {
  $(menus).children("a, button").each(function () {
    var $item = $(this);
    var off = $item.hasClass("disabled");
    $item.attr({ "aria-current": $item.hasClass("active") || null, "aria-disabled": off, tabindex: off ? -1 : 0 });
  });
}
$(document).ready(function () {
  describeMenuItems();
  var observer = new MutationObserver(describeMenuItems);
  $(menus).each(function () {
    observer.observe(this, { subtree: true, childList: true, attributeFilter: ["class"] });
  });
});

// countryName returns what a country is called in the page's language.
function countryName(code) {
  try {
    return new Intl.DisplayNames([hanayoConf.language], { type: "region" }).of(code.toUpperCase());
  } catch {
    return code;
  }
}

// daysAgo returns how long ago something was, in the page's language.
function daysAgo(days) {
  return new Intl.RelativeTimeFormat(hanayoConf.language).format(-days, "day");
}

// formatUnit returns an amount of time as short as possible, such as "3d". Minutes are longer, because
// "3m" is three months.
function formatUnit(amount, unit) {
  return new Intl.NumberFormat(hanayoConf.language, {
    style: "unit",
    unit: unit,
    unitDisplay: unit == "minute" ? "short" : "narrow",
  }).format(amount);
}

// dateLocale is for dates without a time. English ones start with the day, as in "9 March 2022".
var dateLocale = hanayoConf.language == "en" ? "en-gb" : hanayoConf.language;

// formatDateTime is for the text that shows up when the mouse is on a date.
function formatDateTime(isoString) {
  return new Date(isoString).toLocaleString(hanayoConf.language, {
    year: "numeric",
    month: "long",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    timeZoneName: "short",
  });
}

var apiPrivileges = [
  "ReadConfidential",
  "Write",
  "ManageBadges",
  "BetaKeys",
  "ManageSettings",
  "ViewUserAdvanced",
  "ManageUser",
  "ManageRoles",
  "ManageAPIKeys",
  "Blog",
  "APIMeta",
  "Beatmap",
];

function privilegesToString(privs) {
  var privList = [];
  apiPrivileges.forEach(function (value, index) {
    if ((privs & (1 << (index + 1))) != 0) privList.push(value);
  });
  return privList.join(", ");
}

function toggleNavbar() {
  var mobileHeader = $(".mobile-header");
  var menuToggle = $("#mobile-menu-toggle");
  mobileHeader.toggleClass("active");

  // Update aria-expanded state
  if (mobileHeader.hasClass("active")) {
    menuToggle.attr("aria-expanded", "true");
  } else {
    menuToggle.attr("aria-expanded", "false");
  }
}

function countryToCodepoints(country) {
  chars = [];
  country = country.toUpperCase();

  for (let i = 0; i < country.length; i++) {
    chars.push((country.codePointAt(i) + 127397).toString(16));
  }

  return chars.join("-");
}

function toggleModeAvailability(mode, rx) {
  for (i = 0; i <= 3; i++) {
    $(`[data-mode='${i}']`).removeClass("disabled");
  }

  for (i = 0; i <= 2; i++) {
    $(`[data-rx='${i}']`).removeClass("disabled");
  }

  if (rx == 1) {
    // relax does not have mania
    $("[data-mode='3']").addClass("disabled");
  } else if (rx == 2) {
    // autopilot does not have taiko, catch, or mania
    $("[data-mode='1']").addClass("disabled");
    $("[data-mode='2']").addClass("disabled");
    $("[data-mode='3']").addClass("disabled");
  }

  if (mode == 1 || mode == 2) {
    // taiko or catch does not have autopilot
    $("[data-rx='2']").addClass("disabled");
  } else if (mode == 3) {
    // mania does not have relax or autopilot
    $("[data-rx='1']").addClass("disabled");
    $("[data-rx='2']").addClass("disabled");
  }
}

$(document).on("click", ".bbcode-container .bbcode-box-btn", function () {
  const contentBox = $(this).next(".bbcode-box-content");
  const icon = $(this).find(".bbcode-box-icon");

  if (contentBox.hasClass("bbcode-hidden")) {
    contentBox.slideDown(100, () => {
      contentBox.removeClass("bbcode-hidden");
      icon.removeClass("fa-angle-right").addClass("fa-angle-down");
    });
  } else {
    contentBox.slideUp(100, () => {
      contentBox.addClass("bbcode-hidden");
      icon.removeClass("fa-angle-down").addClass("fa-angle-right");
    });
  }
});
