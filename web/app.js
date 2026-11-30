const button = document.getElementById('uploadButton');
const sendMsgButton = document.getElementById('sendMsg');
const msgBox = document.getElementById('msgBox');
const status = document.getElementById('status');
const socketMsg = document.getElementById("socketMsg")

status.textContent = "Connecting..."
sendMsgButton.disabled = true


const url = new URL("/ws", window.location.href);
url.protocol = location.protocol === "https:" ? "wss:" : "ws:";

const socket = new WebSocket(url)

sendMsgButton.addEventListener("click", () => {
    const message = msgBox.value
    if (message === "" ){
        return
    }
    if (socket.readyState === WebSocket.OPEN) {
        socket.send(message)
    }

})

socket.addEventListener("open", () => {
    status.textContent = "Connected"
    sendMsgButton.disabled = false
})

socket.addEventListener("message", (event) => {
    socketMsg.textContent = event.data
})

socket.addEventListener("error", (error) => {
    status.textContent = "Connection Error"
    sendMsgButton.disabled = true
});

socket.addEventListener("close", (event) => {
    status.textContent = "DisConnected"
    sendMsgButton.disabled = true
});