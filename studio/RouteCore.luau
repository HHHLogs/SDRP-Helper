-- Shared by the Studio server and the headless Luau tests.
local Route = {}

function Route.move(world, goal)
    for attempt = 1, 4 do
        world.check()
        if world.near(goal) then return end
        if attempt > 1 then world.detour() end
        local path = world.path(goal)
        if path then
            for i, point in ipairs(path) do
                world.check()
                if not world.walk(point, i) then break end
            end
            world.clear()
            if world.near(goal) then return end
        end
        world.pause(0.25)
    end
    error("Путь перекрыт", 0)
end

-- The only successful terminal state is a fresh scan with no vacant slot.
function Route.run(world, command)
    local points = command.Points or {}
    local car, seller = world.home(command.Car), world.npc(command.NPC)
    local delay = command.Delay / 1000
    local cycles = 0
    local function stage(title)
        world.check()
        local s = world.scan()
        world.report(title, s, cycles)
        return s
    end
    local s = stage("Проверка отсеков")
    while s.filled < s.capacity do
        if s.bag == 0 then
            stage("Пешком к продавцу")
            for _, p in ipairs(points) do Route.move(world, world.point(p)) end
            Route.move(world, seller)
            world.pause(delay)
            s = stage("Покупка")
            local count = math.min(command.Batch, s.capacity - s.filled)
            if count < 1 or not world.near(seller) or not world.buy(count) then
                error("Покупка не состоялась", 0)
            end
            local bought = stage("Куплено · "..count)
            if bought.bag ~= count or bought.coins ~= s.coins - count*s.price then
                error("Покупка не подтверждена", 0)
            end
            world.pause(delay)
            stage("Пешком к машине")
            for i = #points, 1, -1 do Route.move(world, world.point(points[i])) end
        else
            stage("К машине с остатком")
        end
        Route.move(world, car)
        s = stage("Открываю меню загрузки")
        if not world.near(car) then error("Машина вне досягаемости", 0) end
        while s.bag > 0 and s.filled < s.capacity do
            if not s.section or not s.slot then error("Нет доступной ячейки", 0) end
            world.menu(s)
            stage("Отсек "..s.section.." · место "..s.slot)
            world.pause(math.max(delay, 0.25))
            world.check()
            if not world.near(car) or not world.load(s.section, s.slot) then
                error("Загрузка прервана", 0)
            end
            local after = world.scan()
            if after.filled ~= s.filled+1 or after.bag ~= s.bag-1
                or after.used[s.section] ~= s.used[s.section]+1 then
                error("Изменение отсека не подтверждено", 0)
            end
            s = after
        end
        world.menu(s)
        world.pause(0.35)
        world.close()
        cycles += 1
        s = stage("Мест занято · "..s.filled.." / "..s.capacity)
    end
    if s.capacity < 1 or s.filled ~= s.capacity or s.section then
        error("Не все отсеки заполнены", 0)
    end
    stage("Машина заполнена")
end
return Route
