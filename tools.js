// 首先判断变量是什么U、H还是别的的  if (U) return;

var regBtn = [...document.querySelectorAll("button")]
    .find(b => b.textContent.includes("ลงทะเบียน / REGISTER"));

if (!regBtn) throw new Error("未找到注册按钮");

var regKey = Object.keys(regBtn)
    .find(k => k.startsWith("__reactProps$"));

var regHandler = regKey && regBtn[regKey]?.onClick;

if (typeof regHandler !== "function") {
    throw new Error("未找到点击函数");
}

console.log(regHandler.toString());


// 然后执行下列函数，debug住
var regBtn = [...document.querySelectorAll("button")]
    .find(b => b.textContent.includes("ลงทะเบียน / REGISTER"));

if (!regBtn) throw new Error("未找到注册按钮");

var regKey = Object.keys(regBtn)
    .find(k => k.startsWith("__reactProps$"));

var regHandler = regKey && regBtn[regKey]?.onClick;

if (typeof regHandler !== "function") {
    throw new Error("未找到 React 点击函数");
}

debug(regHandler);
regHandler();

// debug住后，修改
U = false;

// 最后放行，就能点了