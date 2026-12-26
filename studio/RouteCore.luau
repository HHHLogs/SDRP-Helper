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

function Route.run(world, command)
    local points = command.Points or {}
    local home = world.home(command.Car)
    local npc = world.npc(command.NPC)
    local function stage(title, fraction, cycles)
        world.check()
        world.report(title, math.floor(100*(cycles+fraction)/command.Loops), cycles)
    end
    stage("К автомобилю", 0, 0)
    Route.move(world, home)
    for cycle = 1, command.Loops do
        local done = cycle - 1
        for i, point in ipairs(points) do
            stage("Маршрут к NPC", 0.4*(i-1)/(#points+1), done)
            Route.move(world, world.point(point))
        end
        stage("К NPC", 0.4, done)
        Route.move(world, npc)
        stage("Получение посылки", 0.45, done)
        world.pause(command.Delay/1000)
        world.check()
        if not world.near(npc) or not world.take(command.NPC) or not world.carrying() then
            error("NPC не передал посылку", 0)
        end
        for i = #points, 1, -1 do
            stage("Обратный маршрут", 0.5+0.4*(#points-i)/(#points+1), done)
            Route.move(world, world.point(points[i]))
        end
        stage("К багажнику", 0.9, done)
        Route.move(world, home)
        stage("Разгрузка", 0.95, done)
        world.pause(command.Delay/1000)
        world.check()
        local count = world.stored(command.Car)
        if not world.near(home) or not world.carrying() or not world.store(command.Car)
            or world.carrying() or world.stored(command.Car) ~= count+1 then
            error("Хранилище не подтвердило приём", 0)
        end
        stage("Посылка доставлена", 0, cycle)
    end
end
return Route
