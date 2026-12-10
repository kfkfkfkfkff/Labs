// Скрипт сайта «Зерно» (учебный, с намеренными проблемами производительности).
(function () {
  // 1. Тяжёлая «инициализация» в основном потоке при загрузке (длинная задача).
  function warmUp() {
    var arr = [];
    for (var i = 0; i < 300000; i++) arr.push(Math.sin(i) * Math.cos(i * 0.5));
    arr.sort(function (a, b) { return a - b; });
    return arr.length;
  }
  warmUp();

  document.addEventListener('DOMContentLoaded', function () {
    // 2. Отзывы строятся скриптом, а не лежат в HTML.
    var reviews = [
      ['Анна', 'Лучший кофе в городе, заказываю уже второй год.'],
      ['Пётр', 'Эфиопия просто космос. Привозят быстро, зерно свежее.'],
      ['Мария', 'Брала в подарок, получатель в восторге.'],
      ['Игорь', 'Хороший эспрессо-купаж, пью каждое утро.']
    ];
    var list = document.getElementById('reviews-list');
    reviews.forEach(function (r) {
      var d = document.createElement('div');
      d.className = 'review';
      d.innerHTML = '<b>' + r[0] + '</b><p>' + r[1] + '</p>';
      list.appendChild(d);
    });

    // 3. Кнопки «В корзину»: тяжёлый обработчик (плохой отклик, INP).
    document.querySelectorAll('.add').forEach(function (b) {
      b.addEventListener('click', function () {
        var t = Date.now();
        while (Date.now() - t < 250) { /* имитация тяжёлой синхронной работы */ }
        b.textContent = 'Добавлено';
      });
    });
  });

  // 4. Рекламный баннер вставляется на самый верх страницы с задержкой и сдвигает весь контент (CLS).
  window.addEventListener('load', function () {
    setTimeout(function () {
      var p = document.createElement('div');
      p.className = 'promo';
      p.textContent = 'Скидка 10% на первый заказ по промокоду ЗЕРНО10';
      document.getElementById('promo-slot').appendChild(promo);
    }, 1200);
  });
})();
