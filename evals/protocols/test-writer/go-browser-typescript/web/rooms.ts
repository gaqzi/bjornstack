type Room = { name: string; seats: number };

const list = document.querySelector<HTMLUListElement>("#rooms")!;

async function showRooms(): Promise<void> {
  const response = await fetch("/api/rooms");
  const rooms: Room[] = await response.json();
  list.replaceChildren(
    ...rooms.map((room) => {
      const item = document.createElement("li");
      item.textContent = room.name;
      return item;
    }),
  );
}

document.querySelector("#load")!.addEventListener("click", showRooms);
