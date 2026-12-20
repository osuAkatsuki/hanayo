// Lazy load ApexCharts only when needed
var apexChartsLoaded = false;
var apexChartsLoading = false;
var apexChartsCallbacks = [];

function loadApexCharts(callback) {
  if (apexChartsLoaded) {
    callback();
    return;
  }

  apexChartsCallbacks.push(callback);

  if (apexChartsLoading) {
    return;
  }

  apexChartsLoading = true;
  var script = document.createElement("script");
  script.src = "https://cdn.jsdelivr.net/npm/apexcharts@5.3.6";
  script.onload = function () {
    apexChartsLoaded = true;
    apexChartsLoading = false;
    apexChartsCallbacks.forEach(function (cb) {
      cb();
    });
    apexChartsCallbacks = [];
  };
  document.head.appendChild(script);
}

// code that is executed on every user profile
$(document).ready(function () {
  // userID is defined in profile.html - exit early if not on a profile page
  if (typeof userID === "undefined") return;

  var wl = window.location;
  var newPathName = wl.pathname;
  if (newPathName.split("/")[2] != userID) {
    newPathName = "/u/" + userID;
  }

  let newSearch = wl.search;

  if (wl.search.indexOf("mode=") === -1) {
    newSearch = "?mode=" + favouriteMode;
  }

  if (wl.search.indexOf("rx=") === -1 || wl.search.indexOf("?rx=") != -1)
    newSearch += "&rx=" + preferRelax;

  if (wl.search != newSearch)
    window.history.replaceState(
      "",
      document.title,
      newPathName + newSearch + wl.hash
    );
  else if (wl.pathname != newPathName)
    window.history.replaceState(
      "",
      document.title,
      newPathName + wl.search + wl.hash
    );

  setDefaultScoreTable();
  toggleModeAvailability(favouriteMode, preferRelax);
  applyPeakRankLabel();

  $("#rx-menu>.simple-banner-swtich").on("click", function (e) {
    e.preventDefault();
    if ($(this).hasClass("active")) return;

    preferRelax = $(this).data("rx");
    toggleModeAvailability(favouriteMode, preferRelax);
    $("[data-mode]:not(.simple-banner-swtich):not([hidden])").attr(
      "hidden",
      ""
    );
    $(
      "[data-mode=" +
        favouriteMode +
        "][data-rx=" +
        preferRelax +
        "]:not(.simple-banner-swtich)"
    ).removeAttr("hidden");
    $("#rx-menu>.active.simple-banner-swtich").removeClass("active");
    var needsLoad = $(
      "#scores-zone>[data-mode=" +
        favouriteMode +
        "][data-loaded=0][data-rx=" +
        preferRelax +
        "]"
    );
    if (needsLoad.length > 0) initialiseScores(needsLoad, favouriteMode);
    $(this).addClass("active");
    window.history.replaceState(
      "",
      document.title,
      `${wl.pathname}?mode=${favouriteMode}&rx=${preferRelax}${wl.hash}`
    );
    initialiseChartGraph(graphType, true);
    applyPeakRankLabel();
    initialiseAchievements();
  });

  // when an item in the mode menu is clicked, it means we should change the mode.
  $("#mode-menu>.simple-banner-swtich").on("click", function (e) {
    e.preventDefault();
    if ($(this).hasClass("active")) return;
    var m = $(this).data("mode");
    favouriteMode = m;
    toggleModeAvailability(m, preferRelax);
    $("[data-mode]:not(.simple-banner-swtich):not([hidden])").attr(
      "hidden",
      ""
    );
    $(
      "[data-mode=" +
        m +
        "][data-rx=" +
        preferRelax +
        "]:not(.simple-banner-swtich)"
    ).removeAttr("hidden");
    $("#mode-menu>.active.simple-banner-swtich").removeClass("active");
    var needsLoad = $(
      "#scores-zone>[data-mode=" +
        m +
        "][data-loaded=0][data-rx=" +
        preferRelax +
        "]"
    );
    if (needsLoad.length > 0) initialiseScores(needsLoad, m);
    $(this).addClass("active");
    window.history.replaceState(
      "",
      document.title,
      `${wl.pathname}?mode=${m}&rx=${preferRelax}${wl.hash}`
    );
    initialiseChartGraph(graphType, true);
    initialiseAchievements();
  });
  initialiseAchievements();
  initialiseUserpage();
  initialiseFriends();
  initialiseChartGraph(graphType, false);
  applyPeakRankLabel();
  // load scores page for the current favourite mode
  var i = function () {
    initialiseScores(
      $(
        "#scores-zone>div[data-mode=" +
          favouriteMode +
          "][data-rx=" +
          preferRelax +
          "]"
      ),
      favouriteMode
    );
  };
  i();
});

function createLabels(dataLength) {
  var labels = [T("Today")];
  for (var i = 1; i < dataLength; i++) labels.push(daysAgo(i));
  return labels.reverse();
}

function applyPeakRankLabel() {
  var modeVal = favouriteMode;
  if (preferRelax == 1) {
    modeVal += 4;
  } else if (preferRelax == 2) {
    modeVal += 8;
  }

  var rankLabel = $(`#global-rank-${preferRelax}-${favouriteMode}`);
  var rankRowText = $(`#global-row-rank-${preferRelax}-${favouriteMode}`);
  var rankRow = $(`#global-row-${preferRelax}-${favouriteMode}`);
  if (!rankLabel) return;

  $.ajax({
    method: "GET",
    dataType: "json",
    url:
      (hanayoConf.profileHistoryAPI || hanayoConf.baseAPI) +
      "/profile-history/peak-rank",
    data: { user_id: userID, mode: modeVal },
    success: function (resp) {
      if (!resp.data.rank) {
        return;
      }

      var rank = addCommas(resp.data.rank);
      var date = Date.parse(resp.data.captured_at);

      var formatter = new Intl.DateTimeFormat(dateLocale, {
        day: "numeric",
        month: "short",
        year: "numeric",
      });
      var formattedDate = formatter.format(date);
      var peak = { rank: rank, date: formattedDate };
      rankLabel.attr("data-tooltip", T("Peak rank: #{{- rank }} on {{- date }}", peak));
      rankRow.removeAttr("hidden");
      rankRowText.text(T("#{{- rank }} on {{- date }}", peak));
    },
  });
}

function changeChart(type) {
  if (graphType == type) return;

  $(`#chart-btn-${graphType}`).removeClass("active");
  $(`#chart-btn-${type}`).addClass("active");

  graphType = type;
  initialiseChartGraph(type, true);
}

function getCountryRank(idx) {
  // country ranks are inconsistient because for now they are missing 1 day off

  var rank = window.countryRankPoints[idx];
  if (rank == undefined || rank == null) {
    return T("N/A");
  }

  return addCommas(rank);
}

function getGraphTooltip({ series, seriesIndex, dataPointIndex, w }) {
  var prefix = graphType == "rank" ? "#" : "";
  return `
      <div
      class="apexcharts-tooltip-title"
      style="font-family: &quot;Rubik&quot;, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, &quot;Segoe UI&quot;, Roboto, &quot;Helvetica Neue&quot;, Arial, &quot;Noto Sans&quot;, sans-serif, &quot;Apple Color Emoji&quot;, &quot;Segoe UI Emoji&quot;, &quot;Segoe UI Symbol&quot;, &quot;Noto Color Emoji&quot;; font-size: 12px; padding: 4px 10px;"
      >${window.graphLabels[dataPointIndex]}</div>
      <div class="apexcharts-tooltip-series-group apexcharts-active" style="order: 1; display: flex; padding: 0 10px 4px 10px;">
        <div class="apexcharts-tooltip-text" style="font-family: Rubik, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, &quot;Segoe UI&quot;, Roboto, &quot;Helvetica Neue&quot;, Arial, &quot;Noto Sans&quot;, sans-serif, &quot;Apple Color Emoji&quot;, &quot;Segoe UI Emoji&quot;, &quot;Segoe UI Symbol&quot;, &quot;Noto Color Emoji&quot;; font-size: 12px;">
          <div class="apexcharts-tooltip-y-group" style="padding: 2px 0;">
            <span class="apexcharts-tooltip-text-y-label">${graphName}: </span>
            <span class="apexcharts-tooltip-text-y-value">${prefix}${addCommas(
    series[seriesIndex][dataPointIndex]
  )}</span>
          </div>
          ${
            graphType == "rank"
              ? `<div class="apexcharts-tooltip-y-group" style="padding: 2px 0;">
            <span class="apexcharts-tooltip-text-y-label">${T("Country Rank")}: </span>
            <span class="apexcharts-tooltip-text-y-value">#${getCountryRank(
              dataPointIndex
            )}</span>
          </div>`
              : ""
          }
          <div class="apexcharts-tooltip-goals-group">
            <span class="apexcharts-tooltip-text-goals-label"></span>
            <span class="apexcharts-tooltip-text-goals-value"></span>
          </div>
          <div class="apexcharts-tooltip-z-group">
            <span class="apexcharts-tooltip-text-z-label"></span>
            <span class="apexcharts-tooltip-text-z-value"></span>
          </div>
        </div>
      </div>
    `;
}

function initialiseChartGraph(graphType, udpate) {
  var modeVal = favouriteMode;
  if (preferRelax == 1) {
    modeVal += 4;
  } else if (preferRelax == 2) {
    modeVal += 8;
  }

  // Read brand colors from CSS variables
  var rootStyles = getComputedStyle(document.documentElement);
  var brandCyan = rootStyles.getPropertyValue('--brand-secondary').trim() || "#2c97fb";
  var brandPurple = rootStyles.getPropertyValue('--brand-primary').trim() || "#a517f7";

  window.graphPoints = [];
  window.countryRankPoints = [];
  window.graphName = graphType == "pp" ? T("Performance Points") : T("Global Rank");
  window.graphColor = graphType == "pp" ? brandCyan : brandPurple;
  var yaxisReverse = graphType == "pp" ? false : true;

  $.ajax({
    method: "GET",
    dataType: "json",
    url:
      (hanayoConf.profileHistoryAPI || hanayoConf.baseAPI) +
      "/profile-history/" +
      graphType,
    data: { user_id: userID, mode: modeVal },
    success: function (resp) {
      var chartCanvas = document.querySelector("#profile-history-graph");
      var chartNotFound = document.querySelector("#profile-history-not-found");

      if (resp.status == "error") {
        chartNotFound.style.display = "block";
        chartCanvas.style.display = "none";
        return;
      }

      chartNotFound.style.display = "none";
      chartCanvas.style.display = "block";
      if (graphType === "rank") {
        window.graphPoints = resp.data.captures.map((x) => x.overall);
        window.countryRankPoints = resp.data.captures.map((x) => x.country);
      } else {
        window.graphPoints = resp.data.captures.map((x) => x.pp);
      }

      var minGraphOffset = Math.min(...window.graphPoints);
      var maxGraphOffset = Math.max(...window.graphPoints);
      var range = maxGraphOffset - minGraphOffset;
      // Add 20% padding, minimum of 5 for small ranges
      var minMaxGraphOffset = Math.max(5, Math.ceil(range * 0.2));

      // Clamp to positive values (rank min 1, PP min 0)
      var yMin = Math.max(graphType === "rank" ? 1 : 0, minGraphOffset - minMaxGraphOffset);
      var yMax = maxGraphOffset + minMaxGraphOffset;

      window.graphLabels = createLabels(window.graphPoints.length);
      var options = {
        series: [
          {
            name: graphName,
            data: window.graphPoints,
          },
        ],
        grid: {
          show: true,
          borderColor: "rgba(255, 255, 255, 0.06)",
          position: "back",
          strokeDashArray: 0,
          xaxis: {
            lines: {
              show: false,
            },
          },
          yaxis: {
            lines: {
              show: true,
            },
          },
          padding: {
            top: 10,
            right: 10,
            bottom: 0,
            left: 10,
          },
        },
        chart: {
          height: 220,
          type: "area",
          fontFamily:
            '"Rubik", ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, "Noto Sans", sans-serif, "Apple Color Emoji", "Segoe UI Emoji", "Segoe UI Symbol", "Noto Color Emoji"',
          zoom: {
            enabled: false,
          },
          toolbar: {
            show: false,
          },
          background: "rgba(0,0,0,0)",
          animations: {
            enabled: true,
            easing: "easeinout",
            speed: 600,
          },
          dropShadow: {
            enabled: true,
            top: 3,
            left: 0,
            blur: 6,
            color: graphColor,
            opacity: 0.3,
          },
        },
        stroke: {
          curve: "smooth",
          width: 3,
        },
        fill: {
          type: "gradient",
          gradient: {
            shade: "dark",
            type: "vertical",
            shadeIntensity: 0.5,
            gradientToColors: [graphColor],
            inverseColors: false,
            opacityFrom: 0.35,
            opacityTo: 0,
            stops: [0, 100],
          },
        },
        colors: [graphColor],
        theme: {
          mode: "dark",
        },
        xaxis: {
          labels: {
            show: true,
            rotate: 0,
            style: {
              colors: "rgba(255, 255, 255, 0.5)",
              fontSize: "11px",
            },
            formatter: function (value) {
              // Show labels only at key positions
              if (value === T("Today")) return value;
              if (value === daysAgo(30)) return formatUnit(30, "day");
              if (value === daysAgo(60)) return formatUnit(60, "day");
              if (value === daysAgo(89)) return formatUnit(90, "day");
              return "";
            },
          },
          categories: window.graphLabels,
          axisTicks: {
            show: false,
          },
          axisBorder: {
            show: false,
          },
          tooltip: {
            enabled: false,
          },
          crosshairs: {
            show: true,
            stroke: {
              color: graphColor,
              width: 1,
              dashArray: 3,
            },
          },
        },
        yaxis: [
          {
            max: yMax,
            min: yMin,
            reversed: yaxisReverse,
            labels: {
              show: true,
              style: {
                colors: "rgba(255, 255, 255, 0.5)",
                fontSize: "11px",
              },
              formatter: function (val) {
                if (graphType === "rank") {
                  return "#" + Math.round(val).toLocaleString();
                } else {
                  if (val >= 1000) {
                    return Math.round(val / 1000).toLocaleString() + "k";
                  }
                  return Math.round(val).toLocaleString();
                }
              },
            },
            tickAmount: 4,
          },
        ],
        tooltip: {
          custom: getGraphTooltip,
        },
        markers: {
          size: 0,
          hover: {
            size: 6,
            sizeOffset: 3,
          },
        },
        dataLabels: {
          enabled: false,
        },
      };

      // Lazy load ApexCharts before creating the chart
      loadApexCharts(function () {
        if (udpate) {
          if ("chart" in window) {
            window.chart.updateOptions(options);
          } else {
            window.chart = new ApexCharts(chartCanvas, options);
            window.chart.render();
          }
        } else {
          window.chart = new ApexCharts(chartCanvas, options);
          window.chart.render();
        }
      });
    },
    error: function () {
      var chartCanvas = document.querySelector("#profile-history-graph");
      var chartNotFound = document.querySelector("#profile-history-not-found");
      chartNotFound.style.display = "block";
      chartCanvas.style.display = "none";
    },
  });
}

function initialiseUserpage() {
  api("users/userpage", { id: userID }, (resp) => {
    var userpage = $("#userpage-content");

    userpage.css("display", "");
    userpage.removeClass("loading");

    if (!resp.userpage_compiled) {
      userpage.html(
        `<div class="empty-state">
        <div class="empty-state-title">` +
          T("No userpage set") +
          `</div>
        <div class="empty-state-description">` +
          T("This user hasn't written anything yet") +
          `</div>
      </div>`
      );
      return;
    }

    userpage.html(resp.userpage_compiled);
  });
}

// Medals come from the database, so scripts/translations has a list of them.
function medalText(text) {
  return medalTranslations[text] || text;
}

function initialiseAchievements() {
  // Compute combined mode value for relax/autopilot support
  // favouriteMode: 0=std, 1=taiko, 2=catch, 3=mania
  // preferRelax: 0=vanilla, 1=relax, 2=autopilot
  // Combined: vanilla=0-3, relax=4-6, autopilot=8
  var combinedMode = favouriteMode;
  if (preferRelax === 1) {
    // Relax: std_rx=4, taiko_rx=5, catch_rx=6
    combinedMode = 4 + favouriteMode;
  } else if (preferRelax === 2) {
    // Autopilot: only std_ap=8
    combinedMode = 8 + favouriteMode;
  }

  api(
    "users/achievements" + (currentUserID == userID ? "?all" : ""),
    { id: userID, mode: combinedMode },
    function (resp) {
      var achievements = resp.achievements;
      // no achievements -- show default message
      if (achievements.length === 0) {
        $("#achievements").empty().append(
          $(
            `<div class='ui sixteen wide column'>
            <div class="empty-state">
              <div class="empty-state-title">` +
              T("No achievements unlocked") +
              `</div>
              <div class="empty-state-description">` +
              T("Keep playing to unlock medals") +
              `</div>
            </div>
          </div>`
          )
        );
        $("#load-more-achievements").remove();
        return;
      }

      var displayAchievements = function (limit, achievedOnly) {
        var $ach = $("#achievements").empty();
        limit = limit < 0 ? achievements.length : limit;
        var shown = 0;
        for (var i = 0; i < achievements.length; i++) {
          var ach = achievements[i];
          if (shown >= limit || (achievedOnly && !ach.achieved)) {
            continue;
          }
          shown++;
          $ach.append(
            $("<div class='ui two wide column'>").append(
              $(
                "<img src='https://assets.ppy.sh/medals/client/" +
                  ach.icon +
                  ".png' alt='" +
                  escapeHTML(medalText(ach.name)) +
                  "' class='" +
                  (!ach.achieved ? "locked-achievement" : "achievement") +
                  "'>"
              ).popup({
                title: medalText(ach.name),
                content: medalText(ach.description),
                position: "bottom center",
                distanceAway: 10,
              })
            )
          );
        }
        // if we've shown nothing, and achievedOnly is enabled, try again
        // this time disabling it.
        if (shown == 0 && achievedOnly) {
          displayAchievements(limit, false);
        }
      };

      // only 8 achievements - hide the button
      // otherwise, show the button and add the click handler
      if (achievements.length <= 8) {
        $("#load-more-achievements").hide();
      } else {
        $("#load-more-achievements")
          .show()
          .removeClass("disabled")
          .off("click")
          .on("click", function () {
            $(this).hide();
            displayAchievements(-1, false);
          });
      }
      displayAchievements(8, false);
    }
  );
}

function initialiseFriends() {
  var b = $("#add-friend-button");
  if (b.length == 0) return;
  api("friends/with", { id: userID }, setFriendOnResponse);
  b.click(friendClick);
}
function setFriendOnResponse(r) {
  var x = 0;
  if (r.friend) x++;
  if (r.mutual) x++;
  setFriend(x);
}
function setFriend(i) {
  var b = $("#add-friend-button");
  b.removeClass("loading green blue red");
  switch (i) {
    case 0:
      b.addClass("blue")
        .attr("title", T("Add friend"))
        .html(`<i class="fas fa-user-plus"></i>`);
      break;
    case 1:
      b.addClass("green")
        .attr("title", T("Remove friend"))
        .html(`<i class="fas fa-user-times"></i>`);
      break;
    case 2:
      b.addClass("red")
        .attr("title", T("Unmutual friend"))
        .html(`<i class="fas fa-user-friends"></i>`);
      break;
  }
  b.attr("data-friends", i > 0 ? 1 : 0);
}
function friendClick() {
  var t = $(this);
  if (t.hasClass("loading")) return;
  t.addClass("loading");
  api(
    "friends/" + (t.attr("data-friends") == 1 ? "del" : "add"),
    { user: userID },
    setFriendOnResponse,
    true
  );
}

var defaultScoreTable;
function setDefaultScoreTable() {
  defaultScoreTable = $("<div class='score-data' />")
    .append($("<div class='scores' />"))
    .append(
      $("<div class='extra-block' />").append(
        $("<a class='show-button'>" + T("Load more") + "</a>").click(
          loadMoreClick
        )
      )
    );
}

function initialiseScores(el, mode) {
  el.attr("data-loaded", "1");
  var pinned = defaultScoreTable.clone(true);
  var best = defaultScoreTable.clone(true);

  var most_played = defaultScoreTable.clone(true);

  var first = defaultScoreTable.clone(true);
  var recent = defaultScoreTable.clone(true);

  let rxAsString = preferRelax != 0 ? (preferRelax == 1 ? "r" : "a") : "v";
  let firstSuffix = `${rxAsString}${mode}`;

  pinned.attr("data-type", "pinned");
  best.attr("data-type", "best");
  most_played.attr("data-type", "most_played");
  first.attr("data-type", "first");
  recent.attr("data-type", "recent");
  el.append(
    $("<div class='ui segments' />").append(
      $("<div class='ui segment margin sui' />").append(
        `<div class='header-top'><h2 class='ui header'>${T(
          "Pinned scores"
        )}</h2></div>`,
        pinned
      ),
      $("<div class='ui segment margin sui' />").append(
        `<div class='header-top'><h2 class='ui header'>${T(
          "Best scores"
        )}</h2></div>`,
        best
      ),
      $("<div class='ui segment margin sui' />").append(
        `<div class='header-top'><h2 class='ui header'>${T(
          "Most played beatmaps"
        )}</h2></div>`,
        most_played
      ),
      $("<div class='ui segment margin sui' />").append(
        `<div class='header-top'><h2 class='ui header'>${T(
          "First Place Ranks"
        )} <span id='first-${firstSuffix}' style='font-size: medium;'>(${T("{{- total }} in total", { total: ".." })})</span></h2></div>`,
        first
      ),
      $("<div class='ui segment margin sui' />").append(
        `<div class='header-top'><h2 class='ui header'>${T(
          "Recent scores"
        )}</h2></div>`,
        recent
      )
    )
  );
  loadScoresPage("pinned", mode);
  loadScoresPage("best", mode);
  loadMostPlayedBeatmaps("most_played", mode);
  loadScoresPage("first", mode);
  loadScoresPage("recent", mode);
  $("#user-scores").removeClass("load-data");
}
function loadMoreClick() {
  var t = $(this);
  if (t.hasClass("disabled")) return;
  t.addClass("disabled");
  var type = t.parents("div[data-type]").data("type");
  var mode = t.parents("div[data-mode]").data("mode");
  loadScoresPage(type, mode);
}

// currentPage for each mode
var currentPage = {
  0: { pinned: 0, best: 0, most_played: 0, recent: 0, first: 0 },
  1: { pinned: 0, best: 0, most_played: 0, recent: 0, first: 0 },
  2: { pinned: 0, best: 0, most_played: 0, recent: 0, first: 0 },
  3: { pinned: 0, best: 0, most_played: 0, recent: 0, first: 0 },
};

var rPage = {
  0: { pinned: 0, best: 0, most_played: 0, recent: 0, first: 0 },
  1: { pinned: 0, best: 0, most_played: 0, recent: 0, first: 0 },
  2: { pinned: 0, best: 0, most_played: 0, recent: 0, first: 0 },
  3: { pinned: 0, best: 0, most_played: 0, recent: 0, first: 0 },
};

var aPage = {
  0: { pinned: 0, best: 0, most_played: 0, recent: 0, first: 0 },
  1: { pinned: 0, best: 0, most_played: 0, recent: 0, first: 0 },
  2: { pinned: 0, best: 0, most_played: 0, recent: 0, first: 0 },
  3: { pinned: 0, best: 0, most_played: 0, recent: 0, first: 0 },
};

const scoreNotFoundElement = `<div class="empty-state" id="not-found-container">
  <div class="empty-state-title">${T("No scores yet")}</div>
  <div class="empty-state-description">${T("Play some maps to see scores here")}</div>
</div>`;

function loadMostPlayedBeatmaps(type, mode) {
  var mostPlayedTable = $(
    "#scores-zone div[data-mode=" +
      mode +
      "][data-rx=" +
      preferRelax +
      "] div[data-type=" +
      type +
      "] .scores"
  );

  var page;
  if (preferRelax == 1) page = ++rPage[mode][type];
  else if (preferRelax == 2) page = ++aPage[mode][type];
  else page = ++currentPage[mode][type];

  api(
    "users/most_played",
    { id: userID, mode: mode, p: page, l: 5, rx: preferRelax },
    function (resp) {
      if (resp.most_played_beatmaps == null) {
        mostPlayedTable.html(scoreNotFoundElement);
        hideLoadMoreButton(type, mode);
        return;
      }

      resp.most_played_beatmaps.forEach(function (el, idx) {
        mostPlayedTable.append(`
			<div class="new map-single" style="cursor: auto">
				<div class="map-content1">
					<div class="map-data">
						<div class="map-image" style="background:linear-gradient( rgb(0 0 0 / 70%), rgb(0 0 0 / 70%) ), url(https://assets.ppy.sh/beatmaps/${
              el.beatmap.beatmapset_id
            }/covers/list.jpg); background-size: cover;">
						</div>
						<div class="map-title-block">
							<div class="map-title">
								<a class="beatmap-link" href="/b/${el.beatmap.beatmap_id}">
									${escapeHTML(el.beatmap.song_name)}
								</a>
							</div>
						</div>
					</div>
				</div>
				<div class="map-content2">
					<div class="score-details d-flex">
						<div class="score-details_right-block">
							<div class="score-details_pp-block">
								<div class="map-pp">
									<i class="fa-solid fa-play"></i> <b>${el.playcount}</b>
								</div>
							</div>
						</div>
					</div>
				</div>
			</div>`);
      });

      var enable = true;
      if (resp.most_played_beatmaps.length != 5) enable = false;

      disableLoadMoreButton(type, mode, enable);
    }
  );
}

var scoreStore = {};
function loadScoresPage(type, mode) {
  var table = $(
    "#scores-zone div[data-mode=" +
      mode +
      "][data-rx=" +
      preferRelax +
      "] div[data-type=" +
      type +
      "] .scores"
  );

  // redirect it to most played load.
  if (type == "most_played") {
    return loadMostPlayedBeatmaps(type, mode);
  }

  var page;
  if (preferRelax == 1) page = ++rPage[mode][type];
  else if (preferRelax == 2) page = ++aPage[mode][type];
  else page = ++currentPage[mode][type];

  api(
    "users/scores/" + type,
    {
      mode: mode,
      p: page,
      l: 10,
      rx: preferRelax,
      id: userID,
      uid: userID,
      actual_id: window.actualID,
    },
    function (r) {
      if (type === "first") {
        let rxAsString =
          preferRelax != 0 ? (preferRelax == 1 ? "r" : "a") : "v";
        let firstSuffix = `${rxAsString}${mode}`;
        $(`#first-${firstSuffix}`).text(`(${T("{{- total }} in total", { total: r.total })})`);
      }

      if (r.scores == null || r.scores.length === 0) {
        disableLoadMoreButton(type, mode);

        let table_score_count = table.children().length;
        if (table_score_count === 0) {
          table.html(scoreNotFoundElement);
          hideLoadMoreButton(type, mode);
          return;
        }
      }

      r.scores.forEach(function (v, idx) {
        scoreStore[v.id] = v;

        if (v.completed >= 2) {
          var scoreRank = getRank(
            mode,
            v.mods,
            v.accuracy,
            v.count_300,
            v.count_100,
            v.count_50,
            v.count_miss
          );
        } else {
          var scoreRank = "F";
        }

        var dataPinned =
          type === "pinned" ? `data-pinnedscoreid="${v.id}"` : "";
        table.append(`
      <div class="new map-single complete-${
        v.completed
      }" data-scoreid="${v.id}" ${dataPinned}>
        <div class="map-content1">
          <div class="map-data">
            <div class="map-image" style="background:linear-gradient( rgb(0 0 0 / 70%), rgb(0 0 0 / 70%) ), url(https://assets.ppy.sh/beatmaps/${
              v.beatmap.beatmapset_id
            }/covers/list.jpg); background-size: cover;">
              <div class="map-grade rank-${scoreRank}">${scoreRank.replace("HD", "")}</div>
            </div>
            <div class="map-title-block">
              <div class="map-title"><a class="beatmap-link">
                ${escapeHTML(v.beatmap.song_name)}
                </a>
              </div>
              <div class="play-stats">
                ${addCommas(
                  v.score
                )} / ${addCommas(v.max_combo)}x ${modBadges(v.mods, mode)}
              </div>
              <div class="map-date">
                <time class="new timeago" datetime="${v.time}" title="${formatDateTime(v.time)}">
                  ${v.time}
                </time>
              </div>
            </div>
          </div>
        </div>
        <div class="map-content2">
          <div class="score-details d-flex">
            <div class="score-details_right-block">
              <div class="score-details_pp-block">
                <div class="map-pp">
                  ${ppOrScore(v.pp, v.score)}
                </div>
                <div class="map-acc">${T("accuracy")}:&nbsp;<b>
                  ${v.accuracy.toFixed(2)}%
                  </b>
                </div>
              </div>
              <div data-btns-score-id='${v.id}'>
                ${downloadStar(v.id)}
                ${
                  userID == window.actualID && !v.pinned
                    ? pinButton(v.id, preferRelax)
                    : ""
                }
                ${
                  userID == window.actualID && v.pinned
                    ? unpinButton(v.id, preferRelax)
                    : ""
                }
              </div>
              <div class="score-details_icon-block">
                <i class="angle right icon"></i>
              </div>
            </div>
          </div>
        </div>
      </div>
      `);
      });
      $(".new.timeago").timeago().removeClass("new");
      $(".new.map-single").click(viewScoreInfo).removeClass("new");
      $(".new.downloadstar")
        .on("click", function (e) {
          e.stopPropagation();
        })
        .removeClass("new");
      $(".new.pinbutton")
        .on("click", function (e) {
          e.stopPropagation();
        })
        .removeClass("new");
      $(".new.unpinbutton")
        .on("click", function (e) {
          e.stopPropagation();
        })
        .removeClass("new");
      var enable = true;
      if (r.scores.length != 10) enable = false;
      disableLoadMoreButton(type, mode, enable);
    }
  );
}
function refreshTable(type) {
  loadScoresPage(type, mode);
}

function do_pin(table, score, mode) {
  scoreStore[score.id] = score;
  if (score.completed >= 2) {
    var scoreRank = getRank(
      mode,
      score.mods,
      score.accuracy,
      score.count_300,
      score.count_100,
      score.count_50,
      score.count_miss
    );
  } else {
    var scoreRank = "F";
  }
  table.append(`
	<div class="new map-single complete-${score.completed}" data-pinnedscoreid="${
    score.id
  }">
		<div class="map-content1">
			<div class="map-data">
				<div class="map-image" style="background:linear-gradient( rgb(0 0 0 / 70%), rgb(0 0 0 / 70%) ), url(https://assets.ppy.sh/beatmaps/${
          score.beatmap.beatmapset_id
        }/covers/list.jpg); background-size: cover;">
					<div class="map-grade rank-${scoreRank}">${scoreRank.replace("HD", "")}</div>
				</div>
				<div class="map-title-block">
					<div class="map-title"><a class="beatmap-link">
						${escapeHTML(score.beatmap.song_name)}
						</a>
					</div>
					<div class="play-stats">
						${addCommas(score.score)} / ${addCommas(score.max_combo)}x ${modBadges(score.mods, mode)}
					</div>
					<div class="map-date">
						<time class="new timeago" datetime="${score.time}">
							${score.time}
						</time>
					</div>
				</div>
			</div>
		</div>
		<div class="map-content2">
			<div class="score-details d-flex">
				<div class="score-details_right-block">
					<div class="score-details_pp-block">
						<div class="map-pp">
							${ppOrScore(score.pp, score.score)}
						</div>
						<div class="map-acc">${T("accuracy")}:&nbsp;<b>
							${score.accuracy.toFixed(2)}%
							</b>
						</div>
					</div>
					${downloadStar(score.id)}
					${userID == window.actualID ? unpinButton(score.id, preferRelax) : ""}
					<div class="score-details_icon-block">
						<i class="angle right icon"></i>
					</div>
				</div>
			</div>
		</div>
	</div>
	`);
}

function pinSuccess(data) {
  score = scoreStore[data["score_id"]];

  var table = $(
    "#scores-zone div[data-mode=" +
      favouriteMode +
      "][data-rx=" +
      preferRelax +
      "] div[data-type=pinned] .scores"
  );
  if (!table) return showMessage("error", T("Tell Flame to fix this"));

  notFoundElement = table.find("#not-found-container");
  if (table[0].childElementCount === 1 && notFoundElement) {
    notFoundElement.remove();
  }

  do_pin(table, score, favouriteMode);
  $(".new.timeago").timeago().removeClass("new");
  $(".new.downloadstar")
    .on("click", function (e) {
      e.stopPropagation();
    })
    .removeClass("new");
  $(".new.unpinbutton")
    .on("click", function (e) {
      e.stopPropagation();
    })
    .removeClass("new");

  var otherScores = $(`[data-btns-score-id="${data["score_id"]}"]`);
  otherScores.find(".pinbutton").remove();

  showMessage("success", T("Score pinned."));
}

function unpinSuccess(data) {
  var table = $(
    "#scores-zone div[data-mode=" +
      favouriteMode +
      "][data-rx=" +
      preferRelax +
      "] div[data-type=pinned] .scores"
  );
  var row = $(`div[data-pinnedscoreid=${data["score_id"]}]`);
  row.remove();

  if (table[0].childElementCount === 0) {
    table.html(scoreNotFoundElement);
  }

  var otherScores = $(`[data-btns-score-id="${data["score_id"]}"]`);
  otherScores.find(".unpinbutton").remove();
  otherScores.append(pinButton(data["score_id"], preferRelax));

  $(".new.pinbutton")
    .on("click", function (e) {
      e.stopPropagation();
    })
    .removeClass("new");

  showMessage("success", T("Score unpinned."));
}

function pinScore(id, rx) {
  api(
    "users/scores/pin",
    { id: id, rx: rx },
    pinSuccess,
    function (data) {},
    true
  );
}

function unpinScore(id, rx) {
  api(
    "users/scores/unpin",
    { id: id, rx: rx },
    unpinSuccess,
    function (data) {},
    true
  );
}

function pinButton(id, rx) {
  return `<a href="#" class="new pinbutton" title="${escapeHTML(T("Pin Score"))}" onclick='pinScore("${id}", ${rx})'><i class='pin icon'></i></a>`;
}

function unpinButton(id, rx) {
  return `<a href="#" class="new unpinbutton" title="${escapeHTML(T("Unpin Score"))}" onclick='unpinScore("${id}", ${rx})'><i class='pin icon'></i></a>`;
}

function downloadStar(id) {
  return (
    "<a href='/web/replays/" +
    id +
    "' title='" +
    escapeHTML(T("Download Replay")) +
    "' class='new downloadstar'><i class='fa-solid fa-download icon'></i></a>"
  );
}

function disableLoadMoreButton(type, mode, enable) {
  var button = $(
    "#scores-zone div[data-mode=" +
      mode +
      "][data-rx=" +
      preferRelax +
      "] div[data-type=" +
      type +
      "] .show-button"
  );
  if (enable) button.removeClass("disabled");
  else button.addClass("disabled");
}
function hideLoadMoreButton(type, mode) {
  var extraBlock = $(
    "#scores-zone div[data-mode=" +
      mode +
      "][data-rx=" +
      preferRelax +
      "] div[data-type=" +
      type +
      "] .extra-block"
  );
  extraBlock.hide();
}
function viewScoreInfo() {
  var scoreid = $(this).data("scoreid");
  if (!scoreid && scoreid !== 0) {
    scoreid = $(this).data("pinnedscoreid");

    if (!scoreid && scoreid !== 0) return;
  }

  var s = scoreStore[scoreid];
  if (s === undefined) return;

  // rows of the table
  var difficulty = s.beatmap.difficulty2[modesShort[s.play_mode]];
  var hits = [
    s.count_300,
    s.count_100,
    s.count_50,
    s.count_geki,
    s.count_katu,
    s.count_miss,
  ];
  var rows = [
    [T("Points"), addCommas(s.score)],
    [T("PP"), addCommas(s.pp)],
    [
      T("Beatmap"),
      "<a href='/b/" +
        s.beatmap.beatmap_id +
        "'>" +
        escapeHTML(s.beatmap.song_name) +
        "</a>",
    ],
    [T("Accuracy"), s.accuracy + "%"],
    [
      T("Max combo"),
      addCommas(s.max_combo) +
        "/" +
        addCommas(s.beatmap.max_combo) +
        (s.full_combo ? " " + T("(full combo)") : ""),
    ],
    [T("Difficulty"), T("{{ stars }} stars", { stars: difficulty })],
    ...(s.mods ? [
          [
            T("Mods"),
            modBadges(s.mods, s.play_mode) +
              " " +
              scoreMultiplier(getMods(s.mods), s.play_mode),
          ],
        ] : []),
    ...hitNames[s.play_mode].map((name, i) => [name, hits[i]]),
    [T("Ranked?"), s.completed == 3 ? T("Yes") : T("No")],
    [T("Achieved"), s.time],
    [T("Mode"), modes[s.play_mode]],
    [
      T("File"),
      "<a href='/web/replays/" +
        s.id +
        "' class='new downloadstar'>" +
        T("Replay") +
        "</a>",
    ],
  ];

  var els = rows.map(([name, value]) =>
    $("<tr />").append(
      $("<td>" + name + "</td>"),
      $("<td>" + value + "</td>")
    )
  );

  $("#score-data-table tr").remove();
  $("#score-data-table").append(els);
  $("#profile-score-modal").modal("show");
}

var hitNames = [
  ["300s", "100s", "50s", T("Gekis"), T("Katus"), T("Misses")],
  [T("GREATs"), T("GOODs"), "50s", T("GREATs (Gekis)"), T("GOODs (Katus)"), T("Misses")],
  [
    T("Fruits (300s)"),
    T("Ticks (100s)"),
    T("Droplets"),
    T("Gekis"),
    T("Droplet misses"),
    T("Misses"),
  ],
  ["300s", "200s", "50s", T("Max 300s"), "100s", T("Misses")],
];

function getRank(gameMode, mods, acc, c300, c100, c50, cmiss) {
  var total = c300 + c100 + c50 + cmiss;

  // Hidden | Flashlight | FadeIn
  var hdfl = (mods & 1049608) > 0;

  var ss = hdfl ? "SSHD" : "SS";
  var s = hdfl ? "SHD" : "S";

  switch (gameMode) {
    case 0:
    case 1:
      var ratio300 = c300 / total;
      var ratio50 = c50 / total;

      if (ratio300 == 1) return ss;

      if (ratio300 > 0.9 && ratio50 <= 0.01 && cmiss == 0) return s;

      if ((ratio300 > 0.8 && cmiss == 0) || ratio300 > 0.9) return "A";

      if ((ratio300 > 0.7 && cmiss == 0) || ratio300 > 0.8) return "B";

      if (ratio300 > 0.6) return "C";

      return "D";

    case 2:
      if (acc == 100) return ss;

      if (acc > 98) return s;

      if (acc > 94) return "A";

      if (acc > 90) return "B";

      if (acc > 85) return "C";

      return "D";

    case 3:
      if (acc == 100) return ss;

      if (acc > 95) return s;

      if (acc > 90) return "A";

      if (acc > 80) return "B";

      if (acc > 70) return "C";

      return "D";
  }
}

function ppOrScore(pp, score) {
  if (pp != 0) return addCommas(Math.round(pp)) + "pp";
  return addCommas(score);
}

function beatmapLink(type, id) {
  if (type == "s") return "<a href='/s/" + id + "'>" + id + "</a>";
  return "<a href='/b/" + id + "'>" + id + "</a>";
}
